package api

import (
	"cmp"
	"net"
	"slices"

	"github.com/go-acme/lego/v5/acme"
)

// TODO(ldez): must be removed in v6.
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

// uniqueIdentifiers removes duplicated identifiers, preserving the order.
func uniqueIdentifiers(identifiers []acme.Identifier) []acme.Identifier {
	uniq := make(map[acme.Identifier]struct{})

	var result []acme.Identifier

	for _, ident := range identifiers {
		if _, ok := uniq[ident]; ok {
			continue
		}

		result = append(result, ident)

		uniq[ident] = struct{}{}
	}

	return result
}

// compareIdentifiers compares 2 slices of [acme.Identifier].
func compareIdentifiers(a, b []acme.Identifier) int {
	// Clones slices to avoid modifying original slices.
	right := slices.Clone(a)
	left := slices.Clone(b)

	slices.SortStableFunc(right, compareIdentifier)
	slices.SortStableFunc(left, compareIdentifier)

	return slices.CompareFunc(right, left, compareIdentifier)
}

func compareIdentifier(right, left acme.Identifier) int {
	return cmp.Or(
		cmp.Compare(right.Type, left.Type),
		cmp.Compare(right.Value, left.Value),
	)
}
