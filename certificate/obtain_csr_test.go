package certificate

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/acme/api"
	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/go-acme/lego/v5/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCertifier_getForCSR_orderProcessingRetryAfter(t *testing.T) {
	start := time.Now()

	var counter atomic.Int32

	server := tester.MockACMEServer().
		Route("POST /finalize",
			http.HandlerFunc(
				func(rw http.ResponseWriter, req *http.Request) {
					counter.Add(1)

					rw.Header().Set("Retry-After", "1")

					servermock.JSONEncode(acme.Order{Status: acme.StatusProcessing}).ServeHTTP(rw, req)
				}),
		).
		Route("POST /order", http.HandlerFunc(
			func(rw http.ResponseWriter, req *http.Request) {
				counter.Add(1)

				var order acme.Order

				if counter.Load() < 3 {
					order.Status = acme.StatusProcessing

					rw.Header().Set("Retry-After", "1")
				} else {
					order.Status = acme.StatusValid
					order.Certificate = fmt.Sprintf("https://%s/certificate", req.Host)
				}

				servermock.JSONEncode(order).ServeHTTP(rw, req)
			}),
		).
		Route("POST /certificate",
			servermock.RawStringResponse(certResponseMock),
		).
		BuildHTTPS(t)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	core, err := api.New(server.Client(), "lego-test", server.URL+"/dir", "", key)
	require.NoError(t, err)

	certifier := NewCertifier(core, &resolverMock{}, CertifierOptions{Timeout: 30 * time.Second})

	order := acme.ExtendedOrder{
		Order: acme.Order{
			Finalize: server.URL + "/finalize",
		},
		Location: server.URL + "/order",
	}

	_, err = certifier.getForCSR(t.Context(), log.Default(), &Resource{}, order, []byte("test-csr"), false, "")
	require.NoError(t, err)

	assert.Equal(t, 3, int(counter.Load()))

	assert.GreaterOrEqual(t, time.Since(start), 2*time.Second)
}

func TestCertifier_checkResponse(t *testing.T) {
	server := tester.MockACMEServer().
		Route("POST /certificate", servermock.RawStringResponse(certResponseMock)).
		BuildHTTPS(t)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err, "Could not generate test key")

	core, err := api.New(server.Client(), "lego-test", server.URL+"/dir", "", key)
	require.NoError(t, err)

	certifier := NewCertifier(core, &resolverMock{}, CertifierOptions{})

	order := acme.ExtendedOrder{
		Order: acme.Order{
			Status:      acme.StatusValid,
			Certificate: server.URL + "/certificate",
		},
	}

	certRes := &Resource{}

	valid, err := certifier.checkResponse(t.Context(), log.Default(), certRes, order, true, "")
	require.NoError(t, err)
	assert.True(t, valid)
	assert.NotNil(t, certRes)
	assert.Empty(t, certRes.ID)
	assert.Empty(t, certRes.Domains)
	assert.Contains(t, certRes.CertStableURL, "/certificate")
	assert.Contains(t, certRes.CertURL, "/certificate")
	assert.Nil(t, certRes.CSR)
	assert.Nil(t, certRes.PrivateKey)
	assert.Equal(t, certResponseMock, string(certRes.Certificate), "Certificate")
	assert.Equal(t, issuerMock, string(certRes.IssuerCertificate), "IssuerCertificate")
}

func TestCertifier_checkResponse_issuerRelUp(t *testing.T) {
	server := tester.MockACMEServer().
		Route("POST /certificate", servermock.RawStringResponse(certResponseMock)).
		BuildHTTPS(t)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err, "Could not generate test key")

	core, err := api.New(server.Client(), "lego-test", server.URL+"/dir", "", key)
	require.NoError(t, err)

	certifier := NewCertifier(core, &resolverMock{}, CertifierOptions{})

	order := acme.ExtendedOrder{
		Order: acme.Order{
			Status:      acme.StatusValid,
			Certificate: server.URL + "/certificate",
		},
	}

	certRes := &Resource{}

	valid, err := certifier.checkResponse(t.Context(), log.Default(), certRes, order, true, "")
	require.NoError(t, err)
	assert.True(t, valid)
	assert.NotNil(t, certRes)
	assert.Empty(t, certRes.ID)
	assert.Empty(t, certRes.Domains)
	assert.Contains(t, certRes.CertStableURL, "/certificate")
	assert.Contains(t, certRes.CertURL, "/certificate")
	assert.Nil(t, certRes.CSR)
	assert.Nil(t, certRes.PrivateKey)
	assert.Equal(t, certResponseMock, string(certRes.Certificate), "Certificate")
	assert.Equal(t, issuerMock, string(certRes.IssuerCertificate), "IssuerCertificate")
}

func TestCertifier_checkResponse_no_bundle(t *testing.T) {
	server := tester.MockACMEServer().
		Route("POST /certificate", servermock.RawStringResponse(certResponseMock)).
		BuildHTTPS(t)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err, "Could not generate test key")

	core, err := api.New(server.Client(), "lego-test", server.URL+"/dir", "", key)
	require.NoError(t, err)

	certifier := NewCertifier(core, &resolverMock{}, CertifierOptions{})

	order := acme.ExtendedOrder{
		Order: acme.Order{
			Status:      acme.StatusValid,
			Certificate: server.URL + "/certificate",
		},
	}

	certRes := &Resource{}

	valid, err := certifier.checkResponse(t.Context(), log.Default(), certRes, order, false, "")
	require.NoError(t, err)
	assert.True(t, valid)
	assert.NotNil(t, certRes)
	assert.Empty(t, certRes.ID)
	assert.Empty(t, certRes.Domains)
	assert.Contains(t, certRes.CertStableURL, "/certificate")
	assert.Contains(t, certRes.CertURL, "/certificate")
	assert.Nil(t, certRes.CSR)
	assert.Nil(t, certRes.PrivateKey)
	assert.Equal(t, certResponseNoBundleMock, string(certRes.Certificate), "Certificate")
	assert.Equal(t, issuerMock, string(certRes.IssuerCertificate), "IssuerCertificate")
}

func TestCertifier_checkResponse_alternate(t *testing.T) {
	server := tester.MockACMEServer().
		Route("POST /certificate",
			http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
				rw.Header().Add("Link",
					fmt.Sprintf(`<https://%s/certificate/1>;title="foo";rel="alternate"`, req.Context().Value(http.LocalAddrContextKey)))

				servermock.RawStringResponse(certResponseMock).ServeHTTP(rw, req)
			})).
		Route("/certificate/1", servermock.RawStringResponse(certResponseMock2)).
		BuildHTTPS(t)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err, "Could not generate test key")

	core, err := api.New(server.Client(), "lego-test", server.URL+"/dir", "", key)
	require.NoError(t, err)

	certifier := NewCertifier(core, &resolverMock{}, CertifierOptions{})

	order := acme.ExtendedOrder{
		Order: acme.Order{
			Status:      acme.StatusValid,
			Certificate: server.URL + "/certificate",
		},
	}

	certRes := &Resource{
		ID:      "example.com",
		Domains: []string{"example.com"},
	}

	valid, err := certifier.checkResponse(t.Context(), log.Default(), certRes, order, true, "DST Root CA X3")
	require.NoError(t, err)

	assert.True(t, valid)
	assert.NotNil(t, certRes)
	assert.Equal(t, "example.com", certRes.ID)
	assert.Equal(t, []string{"example.com"}, certRes.Domains)
	assert.Contains(t, certRes.CertStableURL, "/certificate/1")
	assert.Contains(t, certRes.CertURL, "/certificate/1")
	assert.Nil(t, certRes.CSR)
	assert.Nil(t, certRes.PrivateKey)
	assert.Equal(t, certResponseMock2, string(certRes.Certificate), "Certificate")
	assert.Equal(t, issuerMock2, string(certRes.IssuerCertificate), "IssuerCertificate")
}

func Test_checkOrderStatus(t *testing.T) {
	testCases := []struct {
		desc       string
		order      acme.Order
		requireErr require.ErrorAssertionFunc
		expected   bool
	}{
		{
			desc:       "status valid",
			order:      acme.Order{Status: acme.StatusValid},
			requireErr: require.NoError,
			expected:   true,
		},
		{
			desc:       "status invalid",
			order:      acme.Order{Status: acme.StatusInvalid},
			requireErr: require.Error,
			expected:   false,
		},
		{
			desc:       "status invalid with error",
			order:      acme.Order{Status: acme.StatusInvalid, Error: &acme.ProblemDetails{}},
			requireErr: require.Error,
			expected:   false,
		},
		{
			desc:       "unknown status",
			order:      acme.Order{Status: "foo"},
			requireErr: require.NoError,
			expected:   false,
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			status, err := checkOrderStatus(acme.ExtendedOrder{Order: test.order})
			test.requireErr(t, err)

			assert.Equal(t, test.expected, status)
		})
	}
}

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
		Route("POST /certificate", servermock.RawStringResponse(certResponseMock)).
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
				assert.Equal(t, []byte(certResponseMock), res.Certificate)
				assert.Equal(t, []byte(issuerMock), res.IssuerCertificate)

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
				assert.Equal(t, []byte(certResponseMock), res.Certificate)
				assert.Equal(t, []byte(issuerMock), res.IssuerCertificate)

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
				assert.Equal(t, []byte(certResponseMock), res.Certificate)
				assert.Equal(t, []byte(issuerMock), res.IssuerCertificate)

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
