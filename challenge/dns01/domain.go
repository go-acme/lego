package dns01

import (
	"fmt"
	"strings"

	"github.com/miekg/dns"
)

// ExtractSubDomain extracts the subdomain part from a domain and a zone.
func ExtractSubDomain(domain, zone string) (string, error) {
	canonDomain := dns.Fqdn(domain)
	canonZone := dns.Fqdn(zone)

	if canonDomain == canonZone {
		return "", fmt.Errorf("no subdomain because the domain and the zone are identical: %s", canonDomain)
	}

	if !dns.IsSubDomain(canonZone, canonDomain) {
		return "", fmt.Errorf("%s is not a subdomain of %s", canonDomain, canonZone)
	}

	return strings.TrimSuffix(canonDomain, "."+canonZone), nil
}

// ExtractSubDomainInfo extracts the subdomain part from a domain and a zone.
func ExtractSubDomainInfo(info ChallengeInfo, zone, shorthand string) (string, error) {
	if dns.Fqdn(info.FQDN) == dns.Fqdn(info.EffectiveFQDN) {
		return ExtractSubDomain(info.EffectiveFQDN, zone)
	}

	return extractSubDomainShorthand(info.EffectiveFQDN, zone, shorthand)
}

// extractSubDomainShorthand extracts the subdomain part from a domain and a zone.
// If the domain and the zone are identical the shorthand is returned.
func extractSubDomainShorthand(domain, zone, shorthand string) (string, error) {
	canonDomain := dns.Fqdn(domain)
	canonZone := dns.Fqdn(zone)

	if canonDomain == canonZone {
		return shorthand, nil
	}

	if !dns.IsSubDomain(canonZone, canonDomain) {
		return "", fmt.Errorf("%s is not a subdomain of %s", canonDomain, canonZone)
	}

	return strings.TrimSuffix(canonDomain, "."+canonZone), nil
}
