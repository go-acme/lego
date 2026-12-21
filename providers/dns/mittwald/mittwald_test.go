package mittwald

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/go-acme/lego/v5/providers/dns/mittwald/internal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const envDomain = envNamespace + "DOMAIN"

var envTest = tester.NewEnvTest(EnvToken).WithDomain(envDomain)

func TestNewDNSProvider(t *testing.T) {
	testCases := []struct {
		desc     string
		envVars  map[string]string
		expected string
	}{
		{
			desc: "success",
			envVars: map[string]string{
				EnvToken: "secret",
			},
		},
		{
			desc: "missing credentials",
			envVars: map[string]string{
				EnvToken: "",
			},
			expected: "mittwald: some credentials information are missing: MITTWALD_TOKEN",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			defer envTest.RestoreEnv()

			envTest.ClearEnv()

			envTest.Apply(test.envVars)

			p, err := NewDNSProvider()

			if test.expected == "" {
				assert.NoError(t, err)
				assert.NotNil(t, p)
			} else {
				require.EqualError(t, err, test.expected)
			}
		})
	}
}

func TestNewDNSProviderConfig(t *testing.T) {
	testCases := []struct {
		desc     string
		token    string
		ttl      int
		expected string
	}{
		{
			desc:  "success",
			token: "secret",
		},
		{
			desc:     "missing credentials",
			expected: "mittwald: some credentials information are missing",
		},
		{
			desc:  "invalid TTL",
			token: "secret",
			ttl:   10,
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			config := NewDefaultConfig()
			config.Token = test.token

			if test.ttl > 0 {
				config.TTL = test.ttl
			}

			p, err := NewDNSProviderConfig(config)

			if test.expected == "" {
				assert.NoError(t, err)
				assert.NotNil(t, p)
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

	time.Sleep(2 * time.Second)

	err = provider.CleanUp(t.Context(), envTest.GetDomain(), "", "123d==")
	require.NoError(t, err)
}

func Test_findDomain(t *testing.T) {
	domains := []internal.Domain{
		{
			Domain:    "example.com",
			ProjectID: "a1",
		},
		{
			Domain:    "foo.example.com",
			ProjectID: "a2",
		},
		{
			Domain:    "example.org",
			ProjectID: "b1",
		},
		{
			Domain:    "foo.example.org",
			ProjectID: "b2",
		},
		{
			Domain:    "test.example.org",
			ProjectID: "b3",
		},
	}

	testCases := []struct {
		desc     string
		fqdn     string
		expected internal.Domain
	}{
		{
			desc:     "exact match",
			fqdn:     "example.org.",
			expected: internal.Domain{Domain: "example.org", ProjectID: "b1"},
		},
		{
			desc:     "1 level parent",
			fqdn:     "_acme-challenge.test.example.org.",
			expected: internal.Domain{Domain: "test.example.org", ProjectID: "b3"},
		},
		{
			desc:     "2 levels parent",
			fqdn:     "_acme-challenge.test.example.com.",
			expected: internal.Domain{Domain: "example.com", ProjectID: "a1"},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			domain, err := findDomain(domains, test.fqdn)
			require.NoError(t, err)

			assert.Equal(t, test.expected, domain)
		})
	}
}

func Test_findZone(t *testing.T) {
	zones := []internal.DNSZone{
		{
			Domain: "example.com",
			ID:     "a1",
		},
		{
			Domain: "foo.example.com",
			ID:     "a2",
		},
		{
			Domain: "example.org",
			ID:     "b1",
		},
		{
			Domain: "foo.example.org",
			ID:     "b2",
		},
		{
			Domain: "test.example.org",
			ID:     "b3",
		},
	}

	testCases := []struct {
		desc     string
		fqdn     string
		expected internal.DNSZone
	}{
		{
			desc:     "exact match",
			fqdn:     "example.org.",
			expected: internal.DNSZone{Domain: "example.org", ID: "b1"},
		},
		{
			desc:     "1 level parent",
			fqdn:     "_acme-challenge.test.example.org.",
			expected: internal.DNSZone{Domain: "test.example.org", ID: "b3"},
		},
		{
			desc:     "2 levels parent",
			fqdn:     "_acme-challenge.test.example.com.",
			expected: internal.DNSZone{Domain: "example.com", ID: "a1"},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			zone, err := findZone(zones, test.fqdn)
			require.NoError(t, err)

			assert.Equal(t, test.expected, zone)
		})
	}
}

func mockBuilder() *servermock.Builder[*DNSProvider] {
	return servermock.NewBuilder(
		func(server *httptest.Server) (*DNSProvider, error) {
			config := NewDefaultConfig()
			config.Token = "secret"
			config.HTTPClient = server.Client()

			p, err := NewDNSProviderConfig(config)
			if err != nil {
				return nil, err
			}

			p.client.BaseURL, _ = url.Parse(server.URL)

			return p, nil
		},
		servermock.CheckHeader().
			WithJSONHeaders().
			WithAuthorization("Bearer secret"),
	)
}

func TestDNSProvider_Present(t *testing.T) {
	provider := mockBuilder().
		Route("GET /domains",
			servermock.ResponseFromInternal("domain_list_domains.json"),
		).
		Route("/", servermock.DumpRequest()).
		Route("GET /projects/c7e7cea6-34b0-4b7d-adc7-1b46e3aaca57/dns-zones",
			servermock.ResponseFromInternal("dns_list_dns_zones.json"),
		).
		Route("POST /projects/c7e7cea6-34b0-4b7d-adc7-1b46e3aaca57/dns-zones",
			servermock.ResponseFromInternal("dns_create_dns_zone.json"),
			servermock.CheckRequestJSONBodyFromInternal("dns_create_dns_zone-request.json"),
		).
		Route("PUT /dns-zones/d85ad8f2-0506-4503-9d30-4484a46445bb/record-sets/txt",
			servermock.Noop().
				WithStatusCode(http.StatusNoContent),
			servermock.CheckRequestJSONBodyFromInternal("dns_update_record_set-request.json"),
		).
		Build(t)

	err := provider.Present(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)

	assert.Equal(t, map[string]string{"abc": "d85ad8f2-0506-4503-9d30-4484a46445bb"}, provider.zoneIDs)
}

func TestDNSProvider_CleanUp(t *testing.T) {
	provider := mockBuilder().
		Route("PUT /dns-zones/d85ad8f2-0506-4503-9d30-4484a46445bb/record-sets/txt",
			servermock.Noop().
				WithStatusCode(http.StatusNoContent),
		).
		Build(t)

	provider.zoneIDsMu.Lock()
	provider.zoneIDs["abc"] = "d85ad8f2-0506-4503-9d30-4484a46445bb"
	provider.zoneIDsMu.Unlock()

	err := provider.CleanUp(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)

	assert.Empty(t, provider.zoneIDs)
}
