package certificate

import (
	"crypto/x509"
	"errors"
	"net"
	"strings"
	"testing"

	"github.com/go-acme/lego/v5/acme"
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

			raw, err := createCSR(test.request, privateKey)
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

func TestCertifier_Obtain(t *testing.T) {
	testCases := []struct {
		desc        string
		request     ObtainRequest
		identifiers []acme.Identifier
		resolverErr error
		assertRes   func(t *testing.T, res *Resource)
		expected    string
	}{
		{
			desc:        "no domains",
			request:     ObtainRequest{KeyType: certcrypto.EC256},
			identifiers: []acme.Identifier{{Type: acme.IdentifierTypeDNS, Value: "example.com"}},
			expected:    "no domains to obtain a certificate for",
		},
		{
			desc:        "missing key type",
			request:     ObtainRequest{Domains: []string{"example.com"}},
			identifiers: []acme.Identifier{{Type: acme.IdentifierTypeDNS, Value: "example.com"}},
			expected:    "the key type is missing",
		},
		{
			desc:        "success",
			request:     ObtainRequest{Domains: []string{"example.com"}, KeyType: certcrypto.EC256, Bundle: true},
			identifiers: []acme.Identifier{{Type: acme.IdentifierTypeDNS, Value: "example.com"}},
			assertRes: func(t *testing.T, res *Resource) {
				t.Helper()

				assert.Equal(t, "example.com", res.ID)
				assert.Equal(t, []string{"example.com"}, res.Domains)
			},
		},
		{
			desc:        "success (IP)",
			request:     ObtainRequest{Domains: []string{"127.0.0.1"}, KeyType: certcrypto.EC256, Bundle: true},
			identifiers: []acme.Identifier{{Type: acme.IdentifierTypeIP, Value: "127.0.0.1"}},
			assertRes: func(t *testing.T, res *Resource) {
				t.Helper()

				assert.Equal(t, "127.0.0.1", res.ID)
				assert.Equal(t, []string{"127.0.0.1"}, res.Domains)
			},
		},
		{
			desc:        "resolver failure",
			request:     ObtainRequest{Domains: []string{"example.com"}, KeyType: certcrypto.EC256},
			identifiers: []acme.Identifier{{Type: acme.IdentifierTypeDNS, Value: "example.com"}},
			resolverErr: errors.New("solve error"),
			expected:    "solve error",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			certifier := newObtainTestCertifier(t, test.resolverErr, test.identifiers...)

			res, err := certifier.Obtain(t.Context(), test.request)
			if test.expected != "" {
				require.EqualError(t, err, test.expected)
				assert.Nil(t, res)

				return
			}

			require.NoError(t, err)
			require.NotNil(t, res)

			assert.Equal(t, certcrypto.EC256, res.KeyType)
			assert.NotEmpty(t, res.PrivateKey)
			assert.Contains(t, res.CertURL, "/certificate")
			assert.Contains(t, res.CertStableURL, "/certificate")
			assert.NotEmpty(t, res.CSR)
			assert.Equal(t, []byte(certBundleMock), res.Certificate)
			assert.Equal(t, []byte(issuerBlockMock), res.IssuerCertificate)

			test.assertRes(t, res)
		})
	}
}
