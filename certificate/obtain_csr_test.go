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
