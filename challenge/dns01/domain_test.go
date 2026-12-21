package dns01

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtractSubDomain(t *testing.T) {
	testCases := []struct {
		desc     string
		domain   string
		zone     string
		expected string
	}{
		{
			desc:     "no FQDN",
			domain:   "_acme-challenge.example.com",
			zone:     "example.com",
			expected: "_acme-challenge",
		},
		{
			desc:     "no FQDN zone",
			domain:   "_acme-challenge.example.com.",
			zone:     "example.com",
			expected: "_acme-challenge",
		},
		{
			desc:     "no FQDN domain",
			domain:   "_acme-challenge.example.com",
			zone:     "example.com.",
			expected: "_acme-challenge",
		},
		{
			desc:     "FQDN",
			domain:   "_acme-challenge.example.com.",
			zone:     "example.com.",
			expected: "_acme-challenge",
		},
		{
			desc:     "multi-level subdomain",
			domain:   "_acme-challenge.one.example.com.",
			zone:     "example.com.",
			expected: "_acme-challenge.one",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			subDomain, err := ExtractSubDomain(test.domain, test.zone)
			require.NoError(t, err)

			assert.Equal(t, test.expected, subDomain)
		})
	}
}

func TestExtractSubDomain_errors(t *testing.T) {
	testCases := []struct {
		desc     string
		domain   string
		zone     string
		expected string
	}{
		{
			desc:     "same domain",
			domain:   "example.com",
			zone:     "example.com",
			expected: "no subdomain because the domain and the zone are identical: example.com.",
		},
		{
			desc:     "same domain, no FQDN zone",
			domain:   "example.com.",
			zone:     "example.com",
			expected: "no subdomain because the domain and the zone are identical: example.com.",
		},
		{
			desc:     "same domain, no FQDN domain",
			domain:   "example.com",
			zone:     "example.com.",
			expected: "no subdomain because the domain and the zone are identical: example.com.",
		},
		{
			desc:     "same domain, FQDN",
			domain:   "example.com.",
			zone:     "example.com.",
			expected: "no subdomain because the domain and the zone are identical: example.com.",
		},
		{
			desc:     "zone and domain are unrelated",
			domain:   "_acme-challenge.example.com",
			zone:     "example.org",
			expected: "_acme-challenge.example.com. is not a subdomain of example.org.",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			_, err := ExtractSubDomain(test.domain, test.zone)
			require.EqualError(t, err, test.expected)
		})
	}
}

func TestExtractSubDomainInfo(t *testing.T) {
	testCases := []struct {
		desc     string
		info     ChallengeInfo
		zone     string
		expected string
	}{
		{
			desc: "no FQDN (no CNAME)",
			info: ChallengeInfo{
				FQDN:          "_acme-challenge.example.com",
				EffectiveFQDN: "_acme-challenge.example.com",
			},
			zone:     "example.com",
			expected: "_acme-challenge",
		},
		{
			desc: "no FQDN zone (no CNAME)",
			info: ChallengeInfo{
				FQDN:          "_acme-challenge.example.com.",
				EffectiveFQDN: "_acme-challenge.example.com.",
			},
			zone:     "example.com",
			expected: "_acme-challenge",
		},
		{
			desc: "no FQDN domain (no CNAME)",
			info: ChallengeInfo{
				FQDN:          "_acme-challenge.example.com",
				EffectiveFQDN: "_acme-challenge.example.com",
			},
			zone:     "example.com.",
			expected: "_acme-challenge",
		},
		{
			desc: "FQDN (no CNAME)",
			info: ChallengeInfo{
				FQDN:          "_acme-challenge.example.com.",
				EffectiveFQDN: "_acme-challenge.example.com.",
			},
			zone:     "example.com.",
			expected: "_acme-challenge",
		},
		{
			desc: "multi-level subdomain (no CNAME)",
			info: ChallengeInfo{
				FQDN:          "_acme-challenge.one.example.com.",
				EffectiveFQDN: "_acme-challenge.one.example.com.",
			},
			zone:     "example.com.",
			expected: "_acme-challenge.one",
		},
		{
			desc: "same domain (CNAME)",
			info: ChallengeInfo{
				FQDN:          "_acme-challenge.example.com.",
				EffectiveFQDN: "example.com",
			},
			zone:     "example.com",
			expected: "@",
		},
		{
			desc: "same domain, no FQDN zone (CNAME)",
			info: ChallengeInfo{
				FQDN:          "_acme-challenge.example.com.",
				EffectiveFQDN: "example.com.",
			},
			zone:     "example.com",
			expected: "@",
		},
		{
			desc: "same domain, no FQDN domain (CNAME)",
			info: ChallengeInfo{
				FQDN:          "_acme-challenge.example.com.",
				EffectiveFQDN: "example.com",
			},
			zone:     "example.com.",
			expected: "@",
		},
		{
			desc: "same domain, FQDN (CNAME)",
			info: ChallengeInfo{
				FQDN:          "_acme-challenge.example.com.",
				EffectiveFQDN: "example.com.",
			},
			zone:     "example.com.",
			expected: "@",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			subDomain, err := ExtractSubDomainInfo(test.info, test.zone, "@")
			require.NoError(t, err)

			assert.Equal(t, test.expected, subDomain)
		})
	}
}

func TestExtractSubDomainInfo_errors(t *testing.T) {
	testCases := []struct {
		desc     string
		info     ChallengeInfo
		zone     string
		expected string
	}{
		{
			desc: "same domain (no CNAME)",
			info: ChallengeInfo{
				FQDN:          "example.com",
				EffectiveFQDN: "example.com",
			},
			zone:     "example.com",
			expected: "no subdomain because the domain and the zone are identical: example.com.",
		},
		{
			desc: "same domain, no FQDN zone (no CNAME)",
			info: ChallengeInfo{
				FQDN:          "example.com.",
				EffectiveFQDN: "example.com.",
			},
			zone:     "example.com",
			expected: "no subdomain because the domain and the zone are identical: example.com.",
		},
		{
			desc: "same domain, no FQDN domain (no CNAME)",
			info: ChallengeInfo{
				FQDN:          "example.com",
				EffectiveFQDN: "example.com",
			},
			zone:     "example.com.",
			expected: "no subdomain because the domain and the zone are identical: example.com.",
		},
		{
			desc: "same domain, FQDN (no CNAME)",
			info: ChallengeInfo{
				FQDN:          "example.com.",
				EffectiveFQDN: "example.com.",
			},
			zone:     "example.com.",
			expected: "no subdomain because the domain and the zone are identical: example.com.",
		},
		{
			desc: "zone and domain are unrelated (no CNAME)",
			info: ChallengeInfo{
				FQDN:          "_acme-challenge.example.com",
				EffectiveFQDN: "_acme-challenge.example.com",
			},
			zone:     "example.org",
			expected: "_acme-challenge.example.com. is not a subdomain of example.org.",
		},
		{
			desc: "zone and domain are unrelated (CNAME)",
			info: ChallengeInfo{
				FQDN:          "_acme-challenge.example.com",
				EffectiveFQDN: "example.com",
			},
			zone:     "example.org",
			expected: "example.com. is not a subdomain of example.org.",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			_, err := ExtractSubDomainInfo(test.info, test.zone, "@")
			require.EqualError(t, err, test.expected)
		})
	}
}
