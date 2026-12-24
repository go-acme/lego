package certificate

import (
	"crypto/x509"
	"net"
	"strings"
	"testing"

	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_createCSR(t *testing.T) {
	testCases := []struct {
		desc       string
		request    ObtainRequest
		cn         string
		dnsNames   []string
		ips        []net.IP
		mustStaple bool
	}{
		{
			desc: "no common name by default",
			request: ObtainRequest{
				Domains: []string{"example.com", "www.example.com"},
			},
			dnsNames: []string{"example.com", "www.example.com"},
		},
		{
			desc: "common name enabled",
			request: ObtainRequest{
				Domains:          []string{"example.com", "www.example.com"},
				EnableCommonName: true,
			},
			cn:       "example.com",
			dnsNames: []string{"example.com", "www.example.com"},
		},
		{
			desc: "common name too long",
			request: ObtainRequest{
				Domains:          []string{strings.Repeat("a", 65) + ".example.com"},
				EnableCommonName: true,
			},
			dnsNames: []string{strings.Repeat("a", 65) + ".example.com"},
		},
		{
			desc: "IP is never a common name",
			request: ObtainRequest{
				Domains:          []string{"192.0.2.1", "example.com"},
				EnableCommonName: true,
			},
			dnsNames: []string{"example.com"},
			ips:      []net.IP{net.ParseIP("192.0.2.1").To4()},
		},
		{
			desc: "mixed identifiers with common name",
			request: ObtainRequest{
				Domains:          []string{"example.com", "2001:db8::1", "example.org"},
				EnableCommonName: true,
			},
			cn:       "example.com",
			dnsNames: []string{"example.com", "example.org"},
			ips:      []net.IP{net.ParseIP("2001:db8::1")},
		},
		{
			desc: "must staple",
			request: ObtainRequest{
				Domains:    []string{"example.com"},
				MustStaple: true,
			},
			dnsNames:   []string{"example.com"},
			mustStaple: true,
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			privateKey, err := certcrypto.GeneratePrivateKey(certcrypto.EC384)
			require.NoError(t, err)

			raw, err := createCSR(test.request, identifiersFromDomains(test.request.Domains), privateKey)
			require.NoError(t, err)

			csr, err := x509.ParseCertificateRequest(raw)
			require.NoError(t, err)

			require.NoError(t, csr.CheckSignature())

			assert.Equal(t, test.cn, csr.Subject.CommonName)
			assert.Equal(t, test.dnsNames, csr.DNSNames)
			assert.Equal(t, test.ips, csr.IPAddresses)

			var found bool

			for _, ext := range csr.Extensions {
				if ext.Id.Equal(certcrypto.OCSPMustStapleExtension().Id) {
					found = true
				}
			}

			assert.Equal(t, test.mustStaple, found)
		})
	}
}
