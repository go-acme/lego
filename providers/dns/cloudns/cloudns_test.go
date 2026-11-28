package cloudns

import (
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/require"
)

const envDomain = envNamespace + "DOMAIN"

var envTest = tester.NewEnvTest(
	EnvAuthID,
	EnvSubAuthID,
	EnvAuthPassword).
	WithDomain(envDomain)

func TestNewDNSProvider(t *testing.T) {
	testCases := []struct {
		desc     string
		envVars  map[string]string
		expected string
	}{
		{
			desc: "success auth-id",
			envVars: map[string]string{
				EnvAuthID:       "123",
				EnvSubAuthID:    "",
				EnvAuthPassword: "456",
			},
		},
		{
			desc: "success sub-auth-id",
			envVars: map[string]string{
				EnvAuthID:       "",
				EnvSubAuthID:    "123",
				EnvAuthPassword: "456",
			},
		},
		{
			desc: "missing credentials",
			envVars: map[string]string{
				EnvAuthID:       "",
				EnvSubAuthID:    "",
				EnvAuthPassword: "",
			},
			expected: "cloudns: some credentials information are missing: CLOUDNS_AUTH_ID or CLOUDNS_SUB_AUTH_ID",
		},
		{
			desc: "missing auth-id",
			envVars: map[string]string{
				EnvAuthID:       "",
				EnvSubAuthID:    "",
				EnvAuthPassword: "456",
			},
			expected: "cloudns: some credentials information are missing: CLOUDNS_AUTH_ID or CLOUDNS_SUB_AUTH_ID",
		},
		{
			desc: "missing sub-auth-id",
			envVars: map[string]string{
				EnvAuthID:       "",
				EnvSubAuthID:    "",
				EnvAuthPassword: "456",
			},
			expected: "cloudns: some credentials information are missing: CLOUDNS_AUTH_ID or CLOUDNS_SUB_AUTH_ID",
		},
		{
			desc: "missing auth-password",
			envVars: map[string]string{
				EnvAuthID:       "123",
				EnvSubAuthID:    "",
				EnvAuthPassword: "",
			},
			expected: "cloudns: some credentials information are missing: CLOUDNS_AUTH_PASSWORD",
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
				require.NotNil(t, p.client)
			} else {
				require.EqualError(t, err, test.expected)
			}
		})
	}
}

func TestNewDNSProviderConfig(t *testing.T) {
	testCases := []struct {
		desc         string
		authID       string
		subAuthID    string
		authPassword string
		expected     string
	}{
		{
			desc:         "success auth-id",
			authID:       "123",
			subAuthID:    "",
			authPassword: "456",
		},
		{
			desc:         "success sub-auth-id",
			authID:       "",
			subAuthID:    "123",
			authPassword: "456",
		},
		{
			desc:     "missing credentials",
			expected: "cloudns: credentials missing: authID or subAuthID",
		},
		{
			desc:         "missing auth-id",
			authID:       "",
			subAuthID:    "",
			authPassword: "456",
			expected:     "cloudns: credentials missing: authID or subAuthID",
		},
		{
			desc:         "missing sub-auth-id",
			authID:       "",
			subAuthID:    "",
			authPassword: "456",
			expected:     "cloudns: credentials missing: authID or subAuthID",
		},
		{
			desc:     "missing auth-password",
			authID:   "123",
			expected: "cloudns: credentials missing: authPassword",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			config := NewDefaultConfig()
			config.AuthID = test.authID
			config.SubAuthID = test.subAuthID
			config.AuthPassword = test.authPassword

			p, err := NewDNSProviderConfig(config)

			if test.expected == "" {
				require.NoError(t, err)
				require.NotNil(t, p)
				require.NotNil(t, p.config)
				require.NotNil(t, p.client)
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

func mockBuilder() *servermock.Builder[*DNSProvider] {
	return servermock.NewBuilder(
		func(server *httptest.Server) (*DNSProvider, error) {
			config := NewDefaultConfig()
			config.HTTPClient = server.Client()
			config.AuthID = "myAuthID"
			config.AuthPassword = "myAuthPassword"

			p, err := NewDNSProviderConfig(config)
			if err != nil {
				return nil, err
			}

			p.client.BaseURL, _ = url.Parse(server.URL)

			return p, nil
		},
	)
}

func TestDNSProvider_Present(t *testing.T) {
	provider := mockBuilder().
		Route("GET /get-zone-info.json",
			servermock.ResponseFromInternal("get-zone-info.json"),
			servermock.CheckQueryParameter().Strict().
				With("auth-id", "myAuthID").
				With("auth-password", "myAuthPassword").
				With("domain-name", "example.com"),
		).
		Route("/add-record.json",
			servermock.ResponseFromInternal("add-record.json"),
			servermock.CheckQueryParameter().Strict().
				With("auth-id", "myAuthID").
				With("auth-password", "myAuthPassword").
				With("domain-name", "example.com").
				With("host", "_acme-challenge").
				With("record", "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY").
				With("record-type", "TXT").
				With("ttl", "60"),
		).
		Route("GET /update-status.json",
			servermock.ResponseFromInternal("update-status_1.json"),
			servermock.CheckQueryParameter().Strict().
				With("auth-id", "myAuthID").
				With("auth-password", "myAuthPassword").
				With("domain-name", "example.com"),
		).
		Build(t)

	err := provider.Present(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)
}

func TestDNSProvider_CleanUp(t *testing.T) {
	provider := mockBuilder().
		Route("GET /get-zone-info.json",
			servermock.ResponseFromInternal("get-zone-info.json"),
			servermock.CheckQueryParameter().Strict().
				With("auth-id", "myAuthID").
				With("auth-password", "myAuthPassword").
				With("domain-name", "example.com"),
		).
		Route("GET /records.json",
			servermock.ResponseFromInternal("records.json"),
			servermock.CheckQueryParameter().Strict().
				With("auth-id", "myAuthID").
				With("auth-password", "myAuthPassword").
				With("domain-name", "example.com").
				With("host", "_acme-challenge").
				With("type", "TXT"),
		).
		Route("POST /delete-record.json",
			servermock.ResponseFromInternal("delete-record.json"),
			servermock.CheckQueryParameter().Strict().
				With("auth-id", "myAuthID").
				With("auth-password", "myAuthPassword").
				With("domain-name", "example.com").
				With("record-id", "5769228"),
		).
		Build(t)

	err := provider.CleanUp(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)
}
