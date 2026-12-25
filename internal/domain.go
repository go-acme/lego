package internal

import (
	"github.com/go-acme/lego/v5/log"
	"golang.org/x/net/idna"
)

// PunycodeDomains converts domains to their Punycode encoded versions.
// Only unique domains are returned.
//
// https://www.rfc-editor.org/info/rfc8555/#section-7.1.4
// The domain name MUST be encoded in the form in which it would appear in a certificate.
// That is, it MUST be encoded according to the rules in Section 7 of [RFC5280].
//
// https://www.rfc-editor.org/info/rfc5280/#section-7
func PunycodeDomains(domains []string) []string {
	var punycodedDomains []string

	uniq := make(map[string]struct{})

	for _, domain := range domains {
		if _, ok := uniq[domain]; ok {
			continue
		}

		uniq[domain] = struct{}{}

		punycodedDomain, err := idna.ToASCII(domain)
		if err != nil {
			log.Warn("skip domain: unable to Punycode encode.",
				log.DomainAttr(domain),
				log.ErrorAttr(err),
			)
		} else {
			punycodedDomains = append(punycodedDomains, punycodedDomain)
		}
	}

	return punycodedDomains
}
