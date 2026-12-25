package certificate

import (
	"crypto/x509"

	"github.com/go-acme/lego/v5/acme"
)

func identifiersFromCSR(csr *x509.CertificateRequest) []acme.Identifier {
	var identifiers []acme.Identifier

	if csr.Subject.CommonName != "" {
		identifiers = append(identifiers, acme.Identifier{Value: csr.Subject.CommonName, Type: acme.IdentifierTypeDNS})
	}

	for _, name := range csr.DNSNames {
		identifiers = append(identifiers, acme.Identifier{Value: name, Type: acme.IdentifierTypeDNS})
	}

	for _, address := range csr.IPAddresses {
		identifiers = append(identifiers, acme.Identifier{Value: address.String(), Type: acme.IdentifierTypeIP})
	}

	return identifiers
}
