package bunny

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/nrdcg/bunny-go"
	"github.com/stretchr/testify/assert"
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

func Test_findZone(t *testing.T) {
	testCases := []struct {
		desc     string
		domain   string
		items    []*bunny.DNSZone
		expected *bunny.DNSZone
	}{
		{
			desc:   "found subdomain",
			domain: "_acme-challenge.foo.bar.example.com",
			items: []*bunny.DNSZone{
				{ID: new(int64(1)), Domain: new("example.com")},
				{ID: new(int64(2)), Domain: new("example.org")},
				{ID: new(int64(4)), Domain: new("bar.example.org")},
				{ID: new(int64(5)), Domain: new("bar.example.com")},
				{ID: new(int64(6)), Domain: new("foo.example.com")},
			},
			expected: &bunny.DNSZone{
				ID:     new(int64(5)),
				Domain: new("bar.example.com"),
			},
		},
		{
			desc:   "found the longest subdomain",
			domain: "_acme-challenge.foo.bar.example.com",
			items: []*bunny.DNSZone{
				{ID: new(int64(7)), Domain: new("foo.bar.example.com")},
				{ID: new(int64(1)), Domain: new("example.com")},
				{ID: new(int64(2)), Domain: new("example.org")},
				{ID: new(int64(4)), Domain: new("bar.example.org")},
				{ID: new(int64(5)), Domain: new("bar.example.com")},
				{ID: new(int64(6)), Domain: new("foo.example.com")},
			},
			expected: &bunny.DNSZone{
				ID:     new(int64(7)),
				Domain: new("foo.bar.example.com"),
			},
		},
		{
			desc:   "found apex",
			domain: "_acme-challenge.foo.bar.example.com",
			items: []*bunny.DNSZone{
				{ID: new(int64(1)), Domain: new("example.com")},
				{ID: new(int64(2)), Domain: new("example.org")},
				{ID: new(int64(4)), Domain: new("bar.example.org")},
				{ID: new(int64(6)), Domain: new("foo.example.com")},
			},
			expected: &bunny.DNSZone{
				ID:     new(int64(1)),
				Domain: new("example.com"),
			},
		},
		{
			desc:   "not found",
			domain: "_acme-challenge.foo.bar.example.com",
			items: []*bunny.DNSZone{
				{ID: new(int64(2)), Domain: new("example.org")},
				{ID: new(int64(4)), Domain: new("bar.example.org")},
				{ID: new(int64(6)), Domain: new("foo.example.com")},
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			zones := &bunny.DNSZones{Items: test.items}

			zone := findZone(zones, test.domain)

			assert.Equal(t, test.expected, zone)
		})
	}
}

func Test_possibleDomains(t *testing.T) {
	testCases := []struct {
		desc     string
		domain   string
		expected []string
	}{
		{
			desc:     "apex",
			domain:   "example.com",
			expected: []string{"example.com"},
		},
		{
			desc:     "CCTLD",
			domain:   "example.co.uk",
			expected: []string{"example.co.uk"},
		},
		{
			desc:     "long domain",
			domain:   "_acme-challenge.foo.bar.example.com",
			expected: []string{"_acme-challenge.foo.bar.example.com", "foo.bar.example.com", "bar.example.com", "example.com"},
		},
		{
			desc:   "empty",
			domain: "",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			domains := possibleDomains(test.domain)

			assert.Equal(t, test.expected, domains)
		})
	}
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
		Route("GET /dnszone",
			servermock.ResponseFromFixture("zones.json"),
		).
		Route("PUT /dnszone/2/records",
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
		Route("GET /dnszone",
			servermock.ResponseFromFixture("zones.json"),
		).
		Route("DELETE /dnszone/2/records/3",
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
