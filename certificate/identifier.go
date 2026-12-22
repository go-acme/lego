package certificate

import (
	"crypto/x509"
	"net"

	"github.com/go-acme/lego/v5/acme"
)

func identifiersFromDomains(domains []string) []acme.Identifier {
	uniqIdentifiers := make(map[string]struct{})

	var identifiers []acme.Identifier

	for _, domain := range domains {
		if _, ok := uniqIdentifiers[domain]; ok {
			continue
		}

		ident := acme.Identifier{Value: domain, Type: acme.IdentifierTypeDNS}

		if net.ParseIP(domain) != nil {
			ident.Type = acme.IdentifierTypeIP
		}

		identifiers = append(identifiers, ident)

		uniqIdentifiers[domain] = struct{}{}
	}

	return identifiers
}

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
