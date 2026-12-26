package certificate

import (
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/acme/api"
	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/go-acme/lego/v5/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCertifier_getCertificateData_orderProcessingRetryAfter(t *testing.T) {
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

	_, err = certifier.getCertificateData(t.Context(), log.Default(), &Resource{}, order, []byte("test-csr"), false, "")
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
