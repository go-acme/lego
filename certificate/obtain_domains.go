package certificate

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/x509"
	"errors"
	"net"
	"time"

	"github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/acme/api"
	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/internal"
	"github.com/go-acme/lego/v5/internal/errutils"
	"github.com/go-acme/lego/v5/log"
)

// ObtainRequest The request to obtain certificate.
//
// The first domain in domains is used for the CommonName field of the certificate,
// all other domains are added using the Subject Alternate Names extension.
//
// A new private key is generated for every invocation of the function Obtain.
// If you do not want that you can supply your own private key in the privateKey parameter.
// If this parameter is non-nil it will be used instead of generating a new one.
//
// If `Bundle` is true, the `[]byte` contains both the issuer certificate and your issued certificate as a bundle.
//
// If `AlwaysDeactivateAuthorizations` is true, the authorizations are also relinquished if the obtain request was successful.
// See https://www.rfc-editor.org/info/rfc8555/#section-7.5.2.
type ObtainRequest struct {
	Domains        []string
	MustStaple     bool
	EmailAddresses []string

	PrivateKey crypto.Signer
	KeyType    certcrypto.KeyType

	NotBefore        time.Time
	NotAfter         time.Time
	Bundle           bool
	PreferredChain   string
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

func (r ObtainRequest) EffectiveKeyType() (certcrypto.KeyType, error) {
	if r.PrivateKey == nil {
		return r.KeyType, nil
	}

	return certcrypto.GetPrivateKeyType(r.PrivateKey)
}

// Obtain tries to obtain a single certificate using all domains passed into it.
//
// This function will never return a partial certificate.
// If one domain in the list fails, the whole certificate will fail.
func (c *Certifier) Obtain(ctx context.Context, request ObtainRequest) (*Resource, error) {
	if len(request.Domains) == 0 {
		return nil, errors.New("no domains to obtain a certificate for")
	}

	request.Domains = internal.PunycodeDomains(request.Domains)

	identifiers := identifiersFromDomains(request.Domains)

	privateKey, err := getObtainRequestPrivateKey(request)
	if err != nil {
		return nil, err
	}

	csr, err := createCSR(request, identifiers, privateKey)
	if err != nil {
		return nil, err
	}

	if request.Bundle {
		log.Info("Obtaining bundled certificate.", log.DomainsAttr(request.Domains))
	} else {
		log.Info("Obtaining certificate.", log.DomainsAttr(request.Domains))
	}

	orderOpts := &api.OrderOptions{
		NotBefore:      request.NotBefore,
		NotAfter:       request.NotAfter,
		Profile:        request.Profile,
		ReplacesCertID: request.ReplacesCertID,
	}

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

	log.Info("Validations succeeded; requesting certificates.", log.DomainsAttr(request.Domains))

	failures := errutils.NewDomainsError("certificates")

	certRes := &Resource{
		ID:         request.Domains[0],
		Domains:    request.Domains,
		PrivateKey: certcrypto.PEMEncode(privateKey),
	}

	cert, err := c.getForCSR(ctx, certRes, order, csr, request.Bundle, request.PreferredChain)
	if err != nil {
		for _, auth := range authz {
			failures.Add(challenge.GetTargetedDomain(auth), err)
		}
	}

	if request.AlwaysDeactivateAuthorizations {
		c.deactivateAuthorizations(ctx, order, true)
	}

	if cert != nil {
		cert.KeyType, err = request.EffectiveKeyType()
		if err != nil {
			return nil, err
		}

		cert.PreferredChain = request.PreferredChain
		cert.Profile = request.Profile
	}

	return cert, failures.Join()
}

func getObtainRequestPrivateKey(request ObtainRequest) (crypto.Signer, error) {
	if request.PrivateKey != nil {
		return request.PrivateKey, nil
	}

	if request.KeyType == "" {
		return nil, errors.New("the key type is missing")
	}

	return certcrypto.GeneratePrivateKey(request.KeyType)
}

func createCSR(request ObtainRequest, identifiers []acme.Identifier, privateKey crypto.Signer) ([]byte, error) {
	template := &x509.CertificateRequest{}

	// RFC8555 Section 7.4 "Applying for Certificate Issuance"
	// https://www.rfc-editor.org/info/rfc8555/#section-7.4
	// says:
	//   Clients SHOULD NOT make any assumptions about the sort order of
	//   "identifiers" or "authorizations" elements in the returned order
	//   object.

	// An IP cannot be a CommonName.
	// https://www.rfc-editor.org/info/rfc8738#section-6

	if len(request.Domains[0]) <= 64 && request.EnableCommonName && net.ParseIP(request.Domains[0]) == nil {
		template.Subject.CommonName = request.Domains[0]

		template.DNSNames = append(template.DNSNames, template.Subject.CommonName)
	}

	// The CSR MUST indicate the exact same set of requested identifiers as the initial newOrder request.
	// https://www.rfc-editor.org/rfc/rfc8555.html#section-7.4
	for _, auth := range identifiers {
		if auth.Value != template.Subject.CommonName {
			if ip := net.ParseIP(auth.Value); ip != nil {
				template.IPAddresses = append(template.IPAddresses, ip)
			} else {
				template.DNSNames = append(template.DNSNames, auth.Value)
			}
		}
	}

	if request.MustStaple {
		template.Extensions = append(template.Extensions, certcrypto.OCSPMustStapleExtension())
	}

	return x509.CreateCertificateRequest(rand.Reader, template, privateKey)
}
