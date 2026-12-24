package certificate

import (
	"crypto/x509"
	"crypto/x509/pkix"
	"net"
	"testing"

	"github.com/go-acme/lego/v5/acme"
	"github.com/stretchr/testify/assert"
)

func Test_identifiersFromDomains(t *testing.T) {
	testCases := []struct {
		desc     string
		domains  []string
		expected []acme.Identifier
	}{
		{
			desc:     "empty",
			expected: nil,
		},
		{
			desc:    "DNS and IP",
			domains: []string{"example.com", "192.0.2.1", "2001:db8::1"},
			expected: []acme.Identifier{
				{Type: acme.IdentifierTypeDNS, Value: "example.com"},
				{Type: acme.IdentifierTypeIP, Value: "192.0.2.1"},
				{Type: acme.IdentifierTypeIP, Value: "2001:db8::1"},
			},
		},
		{
			desc:    "duplicates are removed and order is kept",
			domains: []string{"b.example.com", "a.example.com", "b.example.com", "192.0.2.1", "192.0.2.1"},
			expected: []acme.Identifier{
				{Type: acme.IdentifierTypeDNS, Value: "b.example.com"},
				{Type: acme.IdentifierTypeDNS, Value: "a.example.com"},
				{Type: acme.IdentifierTypeIP, Value: "192.0.2.1"},
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.expected, identifiersFromDomains(test.domains))
		})
	}
}

func Test_identifiersFromCSR(t *testing.T) {
	testCases := []struct {
		desc     string
		csr      *x509.CertificateRequest
		expected []acme.Identifier
	}{
		{
			desc:     "empty",
			csr:      &x509.CertificateRequest{},
			expected: nil,
		},
		{
			desc: "common name only",
			csr:  &x509.CertificateRequest{Subject: pkix.Name{CommonName: "example.com"}},
			expected: []acme.Identifier{
				{Type: acme.IdentifierTypeDNS, Value: "example.com"},
			},
		},
		{
			desc: "common name, DNS names and IP addresses",
			csr: &x509.CertificateRequest{
				Subject:     pkix.Name{CommonName: "example.com"},
				DNSNames:    []string{"a.example.com", "b.example.com"},
				IPAddresses: []net.IP{net.ParseIP("192.0.2.1"), net.ParseIP("2001:db8::1")},
			},
			expected: []acme.Identifier{
				{Type: acme.IdentifierTypeDNS, Value: "example.com"},
				{Type: acme.IdentifierTypeDNS, Value: "a.example.com"},
				{Type: acme.IdentifierTypeDNS, Value: "b.example.com"},
				{Type: acme.IdentifierTypeIP, Value: "192.0.2.1"},
				{Type: acme.IdentifierTypeIP, Value: "2001:db8::1"},
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.expected, identifiersFromCSR(test.csr))
		})
	}
}
