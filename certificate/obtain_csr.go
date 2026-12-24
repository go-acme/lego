package certificate

import (
	"context"
	"crypto"
	"crypto/x509"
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
	"github.com/go-acme/lego/v5/log"
)

// ObtainForCSRRequest The request to obtain a certificate matching the CSR passed into it.
//
// If `Bundle` is true, the `[]byte` contains both the issuer certificate and your issued certificate as a bundle.
//
// If `AlwaysDeactivateAuthorizations` is true, the authorizations are also relinquished if the obtain request was successful.
// See https://www.rfc-editor.org/info/rfc8555/#section-7.5.2.
type ObtainForCSRRequest struct {
	CSR *x509.CertificateRequest

	PrivateKey crypto.Signer

	NotBefore      time.Time
	NotAfter       time.Time
	Bundle         bool
	PreferredChain string

	// Deprecated: unused.
	EnableCommonName bool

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

func (r ObtainForCSRRequest) EffectiveKeyType() (certcrypto.KeyType, error) {
	if r.PrivateKey == nil {
		return certcrypto.GetCSRKeyType(r.CSR)
	}

	return certcrypto.GetPrivateKeyType(r.PrivateKey)
}

// ObtainForCSR tries to obtain a certificate matching the CSR passed into it.
//
// The domains are inferred from the CommonName and SubjectAltNames, if any.
// The private key for this CSR is not required.
//
// If bundle is true, the []byte contains both the issuer certificate and your issued certificate as a bundle.
//
// This function will never return a partial certificate.
// If one domain in the list fails, the whole certificate will fail.
func (c *Certifier) ObtainForCSR(ctx context.Context, request ObtainForCSRRequest) (*Resource, error) {
	if request.CSR == nil {
		return nil, errors.New("cannot obtain resource for CSR: CSR is missing")
	}

	// figure out what domains it concerns
	// start with the common name
	domains := certcrypto.ExtractDomainsCSR(request.CSR)

	certRes := &Resource{
		ID:      domains[0],
		Domains: domains,
	}

	logger := log.Default().With(log.DomainsAttr(domains))

	return c.obtainForCSR(ctx, logger, request, certRes)
}

func (c *Certifier) obtainForCSR(ctx context.Context, logger *slog.Logger, request ObtainForCSRRequest, certRes *Resource) (*Resource, error) {
	if request.CSR == nil {
		return nil, errors.New("CSR is missing")
	}

	if request.Bundle {
		logger.Info("Obtaining bundled certificate.")
	} else {
		logger.Info("Obtaining certificate.")
	}

	orderOpts := &api.OrderOptions{
		NotBefore:      request.NotBefore,
		NotAfter:       request.NotAfter,
		Profile:        request.Profile,
		ReplacesCertID: request.ReplacesCertID,
	}

	identifiers := identifiersFromCSR(request.CSR)

	order, err := c.core.Orders.NewWithIdentifiers(ctx, identifiers, orderOpts)
	if err != nil {
		return nil, err
	}

	authz, err := c.getAuthorizations(ctx, order)
	if err != nil {
		// If any challenge fails, return. Do not generate partial SAN certificates.
		c.deactivateAuthorizations(ctx, order, request.AlwaysDeactivateAuthorizations)
		return nil, err
	}

	err = c.resolver.Solve(ctx, authz)
	if err != nil {
		// If any challenge fails, return. Do not generate partial SAN certificates.
		c.deactivateAuthorizations(ctx, order, request.AlwaysDeactivateAuthorizations)
		return nil, err
	}

	logger.Info("Validations succeeded; requesting certificates.")

	failures := errutils.NewDomainsError("certificates")

	if request.PrivateKey != nil {
		certRes.PrivateKey = certcrypto.PEMEncode(request.PrivateKey)
	}

	cert, err := c.getForCSR(ctx, logger, certRes, order, request.CSR.Raw, request.Bundle, request.PreferredChain)
	if err != nil {
		for _, auth := range authz {
			failures.Add(challenge.GetTargetedDomain(auth), err)
		}
	}

	if request.AlwaysDeactivateAuthorizations {
		c.deactivateAuthorizations(ctx, order, true)
	}

	if cert != nil {
		// Add the CSR to the certificate so that it can be used for renewals.
		cert.CSR = certcrypto.PEMEncode(request.CSR)

		cert.KeyType, err = request.EffectiveKeyType()
		if err != nil {
			return nil, err
		}

		cert.PreferredChain = request.PreferredChain
		cert.Profile = request.Profile
	}

	return cert, failures.Join()
}

func (c *Certifier) getForCSR(ctx context.Context, logger *slog.Logger, certRes *Resource, order acme.ExtendedOrder, csr []byte, bundle bool, preferredChain string) (*Resource, error) {
	respOrder, err := c.core.Orders.UpdateForCSR(ctx, order.Finalize, csr)
	if err != nil {
		return nil, err
	}

	certRes.CertURL = respOrder.Certificate

	if respOrder.Status == acme.StatusValid {
		// if the certificate is available right away, shortcut!
		ok, errR := c.checkResponse(ctx, certRes, respOrder, bundle, preferredChain)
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

		done, errW := c.checkResponse(ctx, certRes, ord, bundle, preferredChain)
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
