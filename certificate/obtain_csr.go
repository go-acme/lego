package certificate

import (
	"context"
	"crypto"
	"crypto/x509"
	"errors"
	"time"

	"github.com/go-acme/lego/v5/certcrypto"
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

	kt, err := request.EffectiveKeyType()
	if err != nil {
		return nil, err
	}

	certRes := &Resource{
		ID:             domains[0],
		Domains:        domains,
		KeyType:        kt,
		PreferredChain: request.PreferredChain,
		Profile:        request.Profile,

		// Add the CSR to the resource so that it can be used for renewals.
		CSR: certcrypto.PEMEncode(request.CSR),
	}

	if request.PrivateKey != nil {
		certRes.PrivateKey = certcrypto.PEMEncode(request.PrivateKey)
	}

	logger := log.Default().With(log.DomainsAttr(domains))

	options := obtainOptions{
		NotBefore:                      request.NotBefore,
		NotAfter:                       request.NotBefore,
		Bundle:                         request.Bundle,
		PreferredChain:                 request.PreferredChain,
		Profile:                        request.Profile,
		AlwaysDeactivateAuthorizations: request.AlwaysDeactivateAuthorizations,
		ReplacesCertID:                 request.ReplacesCertID,
	}

	cert, err := c.obtainRaw(ctx, logger, request.CSR.Raw, identifiersFromCSR(request.CSR), options)
	if err != nil {
		return nil, err
	}

	certRes.Certificate = cert.Certificate
	certRes.IssuerCertificate = cert.Issuer
	certRes.CertURL = cert.CertURL
	certRes.CertStableURL = cert.CertURL

	return certRes, err
}
