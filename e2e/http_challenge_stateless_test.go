package e2e

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/certificate"
	"github.com/go-acme/lego/v5/challenge/http01"
	"github.com/go-acme/lego/v5/e2e/internal"
	"github.com/go-acme/lego/v5/e2e/loader"
	"github.com/go-acme/lego/v5/lego"
	"github.com/go-acme/lego/v5/providers/http/stateless"
	"github.com/go-acme/lego/v5/registration"
	"github.com/go-jose/go-jose/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChallengeHTTP_Run_stateless(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	err := load.RunLego(t.Context(),
		"accounts", "register",
		"-m", testEmail1,
		"--accept-tos",
		"-s", caDirectory,
	)
	require.NoError(t, err)

	keyPath := filepath.Join(".lego", "accounts", "localhost_14000", testEmail1, testEmail1+".key")

	raw, err := os.ReadFile(keyPath)
	require.NoError(t, err)

	key, err := certcrypto.ParsePEMPrivateKey(raw)
	require.NoError(t, err)

	startStatelessServer(t, key)

	err = load.RunLego(t.Context(),
		"run",
		"-m", testEmail1,
		"--accept-tos",
		"-s", caDirectory,
		"-d", testDomain1,
		"--http",
		"--http.stateless",
	)
	require.NoError(t, err)
}

func TestChallengeHTTP_Client_Obtain_stateless(t *testing.T) {
	err := os.Setenv("LEGO_CA_CERTIFICATES", "./fixtures/certs/pebble.minica.pem")
	require.NoError(t, err)

	defer func() { _ = os.Unsetenv("LEGO_CA_CERTIFICATES") }()

	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err, "Could not generate test key")

	startStatelessServer(t, privateKey)

	user := &internal.FakeUser{PrivateKey: privateKey}
	config := lego.NewConfig(user)
	config.CADirURL = load.PebbleOptions.HealthCheckURL

	client, err := lego.NewClient(config)
	require.NoError(t, err)

	err = client.Challenge.SetHTTP01Provider(stateless.NewHTTPProvider())
	require.NoError(t, err)

	ctx := t.Context()

	reg, err := client.Registration.Register(ctx, registration.RegisterOptions{TermsOfServiceAgreed: true})
	require.NoError(t, err)

	user.Registration = reg

	resource, err := client.Certificate.Obtain(ctx, certificate.ObtainRequest{
		Domains: []string{testDomain1},
		KeyType: certcrypto.RSA2048,
		Bundle:  true,
	})
	require.NoError(t, err)

	require.NotNil(t, resource)
	assert.Equal(t, testDomain1, resource.ID)
	assert.NotEmpty(t, resource.Certificate)
}

func startStatelessServer(t *testing.T, key crypto.Signer) {
	t.Helper()

	jwk := &jose.JSONWebKey{Key: key.Public()}

	sum, err := jwk.Thumbprint(crypto.SHA256)
	require.NoError(t, err)

	thumbprint := base64.RawURLEncoding.EncodeToString(sum)

	mux := http.NewServeMux()
	mux.HandleFunc("GET "+http01.PathPrefix+"{token}", func(rw http.ResponseWriter, req *http.Request) {
		rw.Header().Set("Content-Type", "text/plain")
		_, _ = rw.Write([]byte(req.PathValue("token") + "." + thumbprint))
	})

	listener, err := net.Listen("tcp", ":5002")
	require.NoError(t, err)

	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	go func() { _ = server.Serve(listener) }()

	t.Cleanup(func() { _ = server.Close() })
}
