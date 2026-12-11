package bunny

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/nrdcg/bunny-go"
	"github.com/stretchr/testify/require"
)

const envDomain = envNamespace + "DOMAIN"

var envTest = tester.NewEnvTest(
	EnvAPIKey).
	WithDomain(envDomain)

func TestNewDNSProvider(t *testing.T) {
	testCases := []struct {
		desc     string
		envVars  map[string]string
		expected string
	}{
		{
			desc: "success",
			envVars: map[string]string{
				EnvAPIKey: "123",
			},
		},
		{
			desc: "missing credentials",
			envVars: map[string]string{
				EnvAPIKey: "",
			},
			expected: "bunny: some credentials information are missing: BUNNY_API_KEY",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			defer envTest.RestoreEnv()

			envTest.ClearEnv()

			envTest.Apply(test.envVars)

			p, err := NewDNSProvider()

			if test.expected == "" {
				require.NoError(t, err)
				require.NotNil(t, p)
				require.NotNil(t, p.config)
			} else {
				require.EqualError(t, err, test.expected)
			}
		})
	}
}

func TestNewDNSProviderConfig(t *testing.T) {
	testCases := []struct {
		desc     string
		apiKey   string
		ttl      int
		expected string
	}{
		{
			desc:   "success",
			ttl:    minTTL,
			apiKey: "123",
		},
		{
			desc:     "missing credentials",
			ttl:      minTTL,
			expected: "bunny: credentials missing",
		},
		{
			desc:   "invalid TTL",
			apiKey: "123",
			ttl:    10,
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			config := NewDefaultConfig()
			config.APIKey = test.apiKey
			config.TTL = test.ttl

			p, err := NewDNSProviderConfig(config)

			if test.expected == "" {
				require.NoError(t, err)
				require.NotNil(t, p)
				require.NotNil(t, p.config)
			} else {
				require.EqualError(t, err, test.expected)
			}
		})
	}
}

func TestLivePresent(t *testing.T) {
	if !envTest.IsLiveTest() {
		t.Skip("skipping live test")
	}

	envTest.RestoreEnv()

	provider, err := NewDNSProvider()
	require.NoError(t, err)

	err = provider.Present(t.Context(), envTest.GetDomain(), "", "123d==")
	require.NoError(t, err)
}

func TestLiveCleanUp(t *testing.T) {
	if !envTest.IsLiveTest() {
		t.Skip("skipping live test")
	}

	envTest.RestoreEnv()

	provider, err := NewDNSProvider()
	require.NoError(t, err)

	err = provider.CleanUp(t.Context(), envTest.GetDomain(), "", "123d==")
	require.NoError(t, err)
}

func mockBuilder() *servermock.Builder[*DNSProvider] {
	return servermock.NewBuilder(
		func(server *httptest.Server) (*DNSProvider, error) {
			client := server.Client()

			var err error

			// The bunny client doesn't expose its base URL, so requests are redirected to the mock server.
			client.Transport, err = newRedirectToTestServer(server)
			if err != nil {
				return nil, err
			}

			config := NewDefaultConfig()
			config.APIKey = "secret"
			config.HTTPClient = client

			return NewDNSProviderConfig(config)
		},
		servermock.CheckHeader().
			WithJSONHeaders().
			With(bunny.AccessKeyHeaderKey, "secret"),
	)
}

func TestDNSProvider_Present(t *testing.T) {
	provider := mockBuilder().
		Route("GET /dnszone/resolve",
			servermock.SubQueryRoutes().
				Route("domain", "_acme-challenge.example.com",
					servermock.ResponseFromFixture("error.json").
						WithStatusCode(http.StatusNotFound),
				).
				Route("domain", "example.com",
					servermock.ResponseFromFixture("resolve.json"),
				),
		).
		Route("GET /dnszone/1234",
			servermock.ResponseFromFixture("zone.json"),
		).
		Route("PUT /dnszone/1234/records",
			servermock.ResponseFromFixture("add_dns_record.json").
				WithStatusCode(http.StatusCreated),
			servermock.CheckRequestJSONBodyFromFixture("add_dns_record-request.json"),
		).
		Build(t)

	err := provider.Present(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)
}

func TestDNSProvider_CleanUp(t *testing.T) {
	provider := mockBuilder().
		Route("GET /dnszone/resolve",
			servermock.SubQueryRoutes().
				Route("domain", "_acme-challenge.example.com",
					servermock.ResponseFromFixture("error.json").
						WithStatusCode(http.StatusForbidden),
				).
				Route("domain", "example.com",
					servermock.ResponseFromFixture("resolve.json"),
				),
		).
		Route("GET /dnszone/1234",
			servermock.ResponseFromFixture("zone.json"),
		).
		Route("DELETE /dnszone/1234/records/42",
			servermock.Noop().
				WithStatusCode(http.StatusNoContent),
		).
		Build(t)

	err := provider.CleanUp(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)
}

type redirectToTestServer struct {
	serverURL *url.URL
	next      http.RoundTripper
}

func newRedirectToTestServer(server *httptest.Server) (*redirectToTestServer, error) {
	serverURL, err := url.Parse(server.URL)
	if err != nil {
		return nil, err
	}

	return &redirectToTestServer{
		serverURL: serverURL,
		next:      server.Client().Transport,
	}, nil
}

func (m *redirectToTestServer) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Scheme = m.serverURL.Scheme
	req.URL.Host = m.serverURL.Host

	return m.next.RoundTrip(req)
}
