package certcrypto

import (
	"crypto/x509"
	"crypto/x509/pkix"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetCertificateMainDomain(t *testing.T) {
	testCases := []struct {
		desc     string
		cert     *x509.Certificate
		expected string
	}{
		{
			desc: "CommonName",
			cert: &x509.Certificate{
				Subject: pkix.Name{
					CommonName: "example.com",
				},
				DNSNames: []string{
					"example.org",
					"example.net",
				},
				IPAddresses: []net.IP{
					net.ParseIP("127.0.0.1"),
				},
			},
			expected: "example.com",
		},
		{
			desc: "DNSNames",
			cert: &x509.Certificate{
				DNSNames: []string{
					"example.org",
					"example.net",
				},
				IPAddresses: []net.IP{
					net.ParseIP("127.0.0.1"),
				},
			},
			expected: "example.org",
		},
		{
			desc: "IPAddresses",
			cert: &x509.Certificate{
				IPAddresses: []net.IP{
					net.ParseIP("127.0.0.1"),
					net.ParseIP("10.0.0.1"),
				},
			},
			expected: "127.0.0.1",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			domain, err := GetCertificateMainDomain(test.cert)
			require.NoError(t, err)

			assert.Equal(t, test.expected, domain)
		})
	}
}

func TestGetCertificateMainDomain_error(t *testing.T) {
	cert := &x509.Certificate{}

	_, err := GetCertificateMainDomain(cert)
	require.EqualError(t, err, "missing domain")
}

func TestExtractDomains(t *testing.T) {
	testCases := []struct {
		desc     string
		cert     *x509.Certificate
		expected []string
	}{
		{
			desc: "all",
			cert: &x509.Certificate{
				Subject: pkix.Name{
					CommonName: "example.com",
				},
				DNSNames: []string{
					"example.org",
					"example.net",
				},
				IPAddresses: []net.IP{
					net.ParseIP("127.0.0.1"),
				},
			},
			expected: []string{
				"example.com",
				"example.org",
				"example.net",
				"127.0.0.1",
			},
		},
		{
			desc: "CommonName",
			cert: &x509.Certificate{
				Subject: pkix.Name{
					CommonName: "example.com",
				},
			},
			expected: []string{
				"example.com",
			},
		},
		{
			desc: "DNSNames",
			cert: &x509.Certificate{
				DNSNames: []string{
					"example.org",
					"example.net",
				},
			},
			expected: []string{
				"example.org",
				"example.net",
			},
		},
		{
			desc: "IPAddresses",
			cert: &x509.Certificate{
				IPAddresses: []net.IP{
					net.ParseIP("127.0.0.1"),
					net.ParseIP("10.0.0.1"),
				},
			},
			expected: []string{
				"127.0.0.1",
				"10.0.0.1",
			},
		},
		{
			desc: "empty",
			cert: &x509.Certificate{},
		},
		{
			desc: "same CommonName and DNSNames",
			cert: &x509.Certificate{
				Subject: pkix.Name{
					CommonName: "example.com",
				},
				DNSNames: []string{
					"example.com",
					"example.org",
					"example.net",
				},
			},
			expected: []string{
				"example.com",
				"example.org",
				"example.net",
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			domains := ExtractDomains(test.cert)

			assert.Equal(t, test.expected, domains)
		})
	}
}

func TestExtractDomainsCSR(t *testing.T) {
	testCases := []struct {
		desc     string
		cert     *x509.CertificateRequest
		expected []string
	}{
		{
			desc: "all",
			cert: &x509.CertificateRequest{
				Subject: pkix.Name{
					CommonName: "example.com",
				},
				DNSNames: []string{
					"example.org",
					"example.net",
				},
				IPAddresses: []net.IP{
					net.ParseIP("127.0.0.1"),
				},
			},
			expected: []string{
				"example.com",
				"example.org",
				"example.net",
				"127.0.0.1",
			},
		},
		{
			desc: "CommonName",
			cert: &x509.CertificateRequest{
				Subject: pkix.Name{
					CommonName: "example.com",
				},
			},
			expected: []string{
				"example.com",
			},
		},
		{
			desc: "DNSNames",
			cert: &x509.CertificateRequest{
				DNSNames: []string{
					"example.org",
					"example.net",
				},
			},
			expected: []string{
				"example.org",
				"example.net",
			},
		},
		{
			desc: "IPAddresses",
			cert: &x509.CertificateRequest{
				IPAddresses: []net.IP{
					net.ParseIP("127.0.0.1"),
					net.ParseIP("10.0.0.1"),
				},
			},
			expected: []string{
				"127.0.0.1",
				"10.0.0.1",
			},
		},
		{
			desc: "empty",
			cert: &x509.CertificateRequest{},
		},
		{
			desc: "same CommonName and DNSNames",
			cert: &x509.CertificateRequest{
				Subject: pkix.Name{
					CommonName: "example.com",
				},
				DNSNames: []string{
					"example.com",
					"example.org",
					"example.net",
				},
			},
			expected: []string{
				"example.com",
				"example.org",
				"example.net",
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			domains := ExtractDomainsCSR(test.cert)

			assert.Equal(t, test.expected, domains)
		})
	}
}

func TestGetCSRMainDomain(t *testing.T) {
	testCases := []struct {
		desc     string
		cert     *x509.CertificateRequest
		expected string
	}{
		{
			desc: "CommonName",
			cert: &x509.CertificateRequest{
				Subject: pkix.Name{
					CommonName: "example.com",
				},
				DNSNames: []string{
					"example.org",
					"example.net",
				},
				IPAddresses: []net.IP{
					net.ParseIP("127.0.0.1"),
				},
			},
			expected: "example.com",
		},
		{
			desc: "DNSNames",
			cert: &x509.CertificateRequest{
				DNSNames: []string{
					"example.org",
					"example.net",
				},
				IPAddresses: []net.IP{
					net.ParseIP("127.0.0.1"),
				},
			},
			expected: "example.org",
		},
		{
			desc: "IPAddresses",
			cert: &x509.CertificateRequest{
				IPAddresses: []net.IP{
					net.ParseIP("127.0.0.1"),
					net.ParseIP("10.0.0.1"),
				},
			},
			expected: "127.0.0.1",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			domain, err := GetCSRMainDomain(test.cert)
			require.NoError(t, err)

			assert.Equal(t, test.expected, domain)
		})
	}
}

func TestGetCSRMainDomain_error(t *testing.T) {
	cert := &x509.CertificateRequest{}

	_, err := GetCSRMainDomain(cert)
	require.EqualError(t, err, "missing domain")
}
