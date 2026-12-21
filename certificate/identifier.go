package certificate

import (
	"net"

	"github.com/go-acme/lego/v5/acme"
)

func createIdentifiers(domains []string) []acme.Identifier {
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
