package certificate

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/acme/api"
	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/internal/errutils"
	"github.com/go-acme/lego/v5/internal/wait"
)

// TODO(ldez): when updating to go1.27, evaluate the fact to embed this struct inside ObtainRequest and ObtainForCSRRequest?
type obtainOptions struct {
	NotBefore      time.Time
	NotAfter       time.Time
	Bundle         bool
	PreferredChain string

	// A string uniquely identifying the profile
	// which will be used to affect issuance of the certificate requested by this Order.
	// - https://datatracker.ietf.org/doc/html/draft-ietf-acme-profiles-03#name-extensions-to-the-order-res
	Profile string

	AlwaysDeactivateAuthorizations bool

	// A string uniquely identifying a previously-issued certificate which this
	// order is intended to replace.
	// - https://www.rfc-editor.org/info/rfc9773/#section-5
	ReplacesCertID string
}

type certData struct {
	Certificate []byte
	Issuer      []byte
	CertURL     string
}

func (c *Certifier) obtainRaw(ctx context.Context, logger *slog.Logger, rawCSR []byte, identifiers []acme.Identifier, options obtainOptions) (*certData, error) {
	if len(rawCSR) == 0 {
		return nil, errors.New("CSR is missing")
	}

	if options.Bundle {
		logger.Info("Obtaining bundled certificate.")
	} else {
		logger.Info("Obtaining certificate.")
	}

	orderOpts := &api.OrderOptions{
		NotBefore:      options.NotBefore,
		NotAfter:       options.NotAfter,
		Profile:        options.Profile,
		ReplacesCertID: options.ReplacesCertID,
	}

	order, err := c.core.Orders.NewWithIdentifiers(ctx, identifiers, orderOpts)
	if err != nil {
		return nil, err
	}

	authz, err := c.getAuthorizations(ctx, order)
	if err != nil {
		// If any challenge fails, return. Do not generate partial SAN certificates.
		c.deactivateAuthorizations(ctx, order, options.AlwaysDeactivateAuthorizations)
		return nil, err
	}

	err = c.resolver.Solve(ctx, authz)
	if err != nil {
		// If any challenge fails, return. Do not generate partial SAN certificates.
		c.deactivateAuthorizations(ctx, order, options.AlwaysDeactivateAuthorizations)
		return nil, err
	}

	logger.Info("Validations succeeded; requesting certificates.")

	failures := errutils.NewDomainsError("certificates")

	cert, err := c.getCertificateData(ctx, logger, order, rawCSR, options.Bundle, options.PreferredChain)
	if err != nil {
		for _, auth := range authz {
			failures.Add(challenge.GetTargetedDomain(auth), err)
		}
	}

	if options.AlwaysDeactivateAuthorizations {
		c.deactivateAuthorizations(ctx, order, true)
	}

	return cert, failures.Join()
}

func (c *Certifier) getCertificateData(ctx context.Context, logger *slog.Logger, order acme.ExtendedOrder, csr []byte, bundle bool, preferredChain string) (*certData, error) {
	respOrder, err := c.core.Orders.UpdateForCSR(ctx, order.Finalize, csr)
	if err != nil {
		return nil, err
	}

	certRes := &certData{}

	if respOrder.Status == acme.StatusValid {
		// if the certificate is available right away, shortcut!
		ok, errR := c.checkResponse(ctx, logger, certRes, respOrder, bundle, preferredChain)
		if errR != nil {
			return nil, errR
		}

		if ok {
			return certRes, nil
		}
	}

	timeout := c.options.Timeout
	if c.options.Timeout <= 0 {
		timeout = 30 * time.Second
	}

	interval := timeout / 60

	logger.Info("Waiting for certificates.",
		slog.Duration("timeout", timeout),
		slog.Duration("interval", interval),
	)

	if respOrder.RetryAfter > 0 {
		time.Sleep(respOrder.RetryAfter)
	}

	err = wait.ForNext(timeout, interval, func() (bool, time.Duration, error) {
		ord, errW := c.core.Orders.Get(ctx, order.Location)
		if errW != nil {
			return false, 0, errW
		}

		done, errW := c.checkResponse(ctx, logger, certRes, ord, bundle, preferredChain)
		if errW != nil {
			return false, ord.RetryAfter, errW
		}

		return done, ord.RetryAfter, nil
	})
	if err != nil {
		return nil, fmt.Errorf("acme: %w", err)
	}

	return certRes, nil
}

// checkResponse checks to see if the certificate is ready and a link is contained in the response.
//
// If so, loads it into certRes and returns true.
// If the cert is not yet ready, it returns false.
//
// The certRes input should already have the Domain (common name) field populated.
//
// If bundle is true, the certificate will be bundled with the issuer's cert.
func (c *Certifier) checkResponse(ctx context.Context, logger *slog.Logger, certRes *certData, order acme.ExtendedOrder, bundle bool, preferredChain string) (bool, error) {
	valid, err := checkOrderStatus(order)
	if err != nil || !valid {
		return valid, err
	}

	certs, err := c.core.Certificates.GetAll(ctx, order.Certificate, bundle)
	if err != nil {
		return false, err
	}

	// Set the default certificate
	certRes.Issuer = certs[order.Certificate].Issuer
	certRes.Certificate = certs[order.Certificate].Cert
	certRes.CertURL = order.Certificate

	if preferredChain == "" {
		logger.Info("Server responded with a certificate.")

		return true, nil
	}

	for link, cert := range certs {
		ok, err := hasPreferredChain(cert.Issuer, preferredChain)
		if err != nil {
			return false, err
		}

		if ok {
			logger.Info("Server responded with a certificate.",
				slog.String("preferredChain", preferredChain),
			)

			certRes.Issuer = cert.Issuer
			certRes.Certificate = cert.Cert
			certRes.CertURL = link

			return true, nil
		}
	}

	logger.Warn("lego has been configured to prefer certificate chains with issuer, but no chain from the CA matched this issuer. Using the default certificate chain instead.",
		slog.String("preferredChain", preferredChain),
	)

	return true, nil
}

func hasPreferredChain(issuer []byte, preferredChain string) (bool, error) {
	certs, err := certcrypto.ParsePEMBundle(issuer)
	if err != nil {
		return false, err
	}

	topCert := certs[len(certs)-1]

	if topCert.Issuer.CommonName == preferredChain {
		return true, nil
	}

	return false, nil
}

func checkOrderStatus(order acme.ExtendedOrder) (bool, error) {
	switch order.Status {
	case acme.StatusValid:
		return true, nil
	case acme.StatusInvalid:
		return false, fmt.Errorf("invalid order: %w", order.Err())
	default:
		return false, nil
	}
}
