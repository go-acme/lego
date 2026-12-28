package certificate

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"testing"

	"github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/acme/api"
	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newObtainTestCertifier(t *testing.T, resolverErr error, identifiers ...acme.Identifier) *Certifier {
	t.Helper()

	server := tester.MockACMEServer().
		Route("POST /newOrder", http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			rw.Header().Set("Location", fmt.Sprintf("https://%s/order", req.Host))

			servermock.JSONEncode(acme.Order{
				Status:      acme.StatusPending,
				Identifiers: identifiers,
				Finalize:    fmt.Sprintf("https://%s/finalize", req.Host),
			}).ServeHTTP(rw, req)
		})).
		Route("POST /finalize", http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			servermock.JSONEncode(acme.Order{
				Status:      acme.StatusValid,
				Certificate: fmt.Sprintf("https://%s/certificate", req.Host),
			}).ServeHTTP(rw, req)
		})).
		Route("POST /certificate", servermock.RawStringResponse(certBundleMock)).
		BuildHTTPS(t)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	core, err := api.New(server.Client(), "lego-test", server.URL+"/dir", "", key)
	require.NoError(t, err)

	return NewCertifier(core, &resolverMock{error: resolverErr}, CertifierOptions{})
}

func TestCertifier_ObtainForCSR(t *testing.T) {
	key, err := certcrypto.GeneratePrivateKey(certcrypto.EC256)
	require.NoError(t, err)

	testCases := []struct {
		desc        string
		csrTemplate *x509.CertificateRequest
		request     ObtainForCSRRequest
		identifiers []acme.Identifier
		resolverErr error
		expected    string
		assertRes   func(t *testing.T, res *Resource)
	}{
		{
			desc:     "missing CSR",
			request:  ObtainForCSRRequest{},
			expected: "cannot obtain resource for CSR: CSR is missing",
		},
		{
			desc:        "success with private key",
			csrTemplate: &x509.CertificateRequest{DNSNames: []string{"example.com"}},
			request:     ObtainForCSRRequest{PrivateKey: key, Bundle: true},
			identifiers: []acme.Identifier{{Type: acme.IdentifierTypeDNS, Value: "example.com"}},
			assertRes: func(t *testing.T, res *Resource) {
				t.Helper()

				assert.Equal(t, "example.com", res.ID)
				assert.Equal(t, []string{"example.com"}, res.Domains)
				assert.Equal(t, []byte(certBundleMock), res.Certificate)
				assert.Equal(t, []byte(issuerBlockMock), res.IssuerCertificate)

				assert.Equal(t, certcrypto.PEMEncode(key), res.PrivateKey)
			},
		},
		{
			desc:        "success (IP)",
			csrTemplate: &x509.CertificateRequest{IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)}},
			request:     ObtainForCSRRequest{PrivateKey: key, Bundle: true},
			identifiers: []acme.Identifier{{Type: acme.IdentifierTypeIP, Value: "127.0.0.1"}},
			assertRes: func(t *testing.T, res *Resource) {
				t.Helper()

				assert.Equal(t, "127.0.0.1", res.ID)
				assert.Equal(t, []string{"127.0.0.1"}, res.Domains)
				assert.Equal(t, []byte(certBundleMock), res.Certificate)
				assert.Equal(t, []byte(issuerBlockMock), res.IssuerCertificate)

				assert.Equal(t, certcrypto.PEMEncode(key), res.PrivateKey)
			},
		},
		{
			desc:        "success without private key",
			csrTemplate: &x509.CertificateRequest{DNSNames: []string{"example.com"}},
			request:     ObtainForCSRRequest{Bundle: true},
			identifiers: []acme.Identifier{{Type: acme.IdentifierTypeDNS, Value: "example.com"}},
			assertRes: func(t *testing.T, res *Resource) {
				t.Helper()

				assert.Equal(t, "example.com", res.ID)
				assert.Equal(t, []string{"example.com"}, res.Domains)
				assert.Equal(t, []byte(certBundleMock), res.Certificate)
				assert.Equal(t, []byte(issuerBlockMock), res.IssuerCertificate)

				assert.Nil(t, res.PrivateKey)
			},
		},
		{
			desc:        "resolver failure",
			csrTemplate: &x509.CertificateRequest{DNSNames: []string{"example.com"}},
			request:     ObtainForCSRRequest{},
			identifiers: []acme.Identifier{{Type: "dns", Value: "example.com"}},
			resolverErr: errors.New("solve error"),
			expected:    "solve error",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			certifier := newObtainTestCertifier(t, test.resolverErr, test.identifiers...)

			var csr *x509.CertificateRequest

			if test.csrTemplate != nil {
				rawCSR, err := x509.CreateCertificateRequest(rand.Reader, test.csrTemplate, key)
				require.NoError(t, err)

				csr, err = x509.ParseCertificateRequest(rawCSR)
				require.NoError(t, err)

				test.request.CSR = csr
			}

			res, err := certifier.ObtainForCSR(t.Context(), test.request)
			if test.expected != "" {
				require.EqualError(t, err, test.expected)
				assert.Nil(t, res)

				return
			}

			require.NoError(t, err)
			require.NotNil(t, res)

			assert.Equal(t, certcrypto.EC256, res.KeyType)
			assert.Contains(t, res.CertURL, "/certificate")
			assert.Contains(t, res.CertStableURL, "/certificate")
			assert.Equal(t, certcrypto.PEMEncode(csr), res.CSR)

			test.assertRes(t, res)
		})
	}
}
