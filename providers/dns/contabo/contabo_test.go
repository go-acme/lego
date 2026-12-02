package contabo

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/go-acme/lego/v5/providers/dns/contabo/internal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const envDomain = envNamespace + "DOMAIN"

var envTest = tester.NewEnvTest(
	EnvUsername,
	EnvPassword,
	EnvClientID,
	EnvClientSecret,
).WithDomain(envDomain)

func TestNewDNSProvider(t *testing.T) {
	testCases := []struct {
		desc     string
		envVars  map[string]string
		expected string
	}{
		{
			desc: "success",
			envVars: map[string]string{
				EnvUsername:     "user123",
				EnvPassword:     "pwd123",
				EnvClientID:     "client123",
				EnvClientSecret: "secret123",
			},
		},
		{
			desc: "missing username",
			envVars: map[string]string{
				EnvUsername:     "",
				EnvPassword:     "pwd123",
				EnvClientID:     "client123",
				EnvClientSecret: "secret123",
			},
			expected: "contabo: some credentials information are missing: CONTABO_USERNAME",
		},
		{
			desc: "missing password",
			envVars: map[string]string{
				EnvUsername:     "user123",
				EnvPassword:     "",
				EnvClientID:     "client123",
				EnvClientSecret: "secret123",
			},
			expected: "contabo: some credentials information are missing: CONTABO_PASSWORD",
		},
		{
			desc: "missing client ID",
			envVars: map[string]string{
				EnvUsername:     "user123",
				EnvPassword:     "pwd123",
				EnvClientID:     "",
				EnvClientSecret: "secret123",
			},
			expected: "contabo: some credentials information are missing: CONTABO_CLIENT_ID",
		},
		{
			desc: "missing client secret",
			envVars: map[string]string{
				EnvUsername:     "user123",
				EnvPassword:     "pwd123",
				EnvClientID:     "client123",
				EnvClientSecret: "",
			},
			expected: "contabo: some credentials information are missing: CONTABO_CLIENT_SECRET",
		},
		{
			desc:     "missing credentials",
			envVars:  map[string]string{},
			expected: "contabo: some credentials information are missing: CONTABO_USERNAME,CONTABO_PASSWORD,CONTABO_CLIENT_ID,CONTABO_CLIENT_SECRET",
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
		username     string
		password     string
		clientID     string
		clientSecret string
		expected     string
	}{
		{
			desc:         "success",
			username:     "user123",
			password:     "pwd123",
			clientID:     "client123",
			clientSecret: "secret123",
		},
		{
			desc:         "missing username",
			password:     "pwd123",
			clientID:     "client123",
			clientSecret: "secret123",
			expected:     "contabo: username is missing in credentials information",
		},
		{
			desc:         "missing password",
			username:     "user123",
			clientID:     "client123",
			clientSecret: "secret123",
			expected:     "contabo: password is missing in credentials information",
		},
		{
			desc:         "missing client ID",
			username:     "user123",
			password:     "pwd123",
			clientSecret: "secret123",
			expected:     "contabo: client ID is missing in credentials information",
		},
		{
			desc:     "missing client secret",
			username: "user123",
			password: "pwd123",
			clientID: "client123",
			expected: "contabo: client secret is missing in credentials information",
		},
		{
			desc:     "missing credentials",
			expected: "contabo: username is missing in credentials information",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			config := NewDefaultConfig()
			config.Username = test.username
			config.Password = test.password
			config.ClientID = test.clientID
			config.ClientSecret = test.clientSecret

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

	err = provider.CleanUp(t.Context(), envTest.GetDomain(), "", "123d==")
	require.NoError(t, err)
}

func oauthServer(t *testing.T) string {
	t.Helper()

	return servermock.NewBuilder[string](
		func(server *httptest.Server) (string, error) {
			return server.URL, nil
		}).
		Route("POST /",
			servermock.ResponseFromInternal("auth.json"),
			servermock.CheckHeader().
				WithContentTypeFromURLEncoded(),
			servermock.CheckForm().Strict().
				With("client_id", "client123").
				With("client_secret", "secret123").
				With("grant_type", "password").
				With("password", "pwd123").
				With("username", "user123"),
		).
		Build(t)
}

func mockBuilder(tokenURL string) *servermock.Builder[*DNSProvider] {
	return servermock.NewBuilder(
		func(server *httptest.Server) (*DNSProvider, error) {
			config := NewDefaultConfig()
			config.Username = "user123"
			config.Password = "pwd123"
			config.ClientID = "client123"
			config.ClientSecret = "secret123"

			authConfig := internal.CreateOAuthConfig(tokenURL, config.ClientID, config.ClientSecret)

			p, err := newDNSProviderConfig(config, authConfig)
			if err != nil {
				return nil, err
			}

			p.client.BaseURL, _ = url.Parse(server.URL)

			return p, nil
		},
		servermock.CheckHeader().
			WithJSONHeaders().
			WithAuthorization("Bearer at123"),
	)
}

func TestDNSProvider_Present(t *testing.T) {
	provider := mockBuilder(oauthServer(t)).
		Route("POST /dns/zones/example.com/records",
			servermock.ResponseFromInternal("create_record.json"),
			servermock.CheckRequestJSONBodyFromInternal("create_record-request.json"),
		).
		Build(t)

	err := provider.Present(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)

	assert.Equal(t, map[string]int64{"abc": 1122}, provider.recordIDs)
}

func TestDNSProvider_CleanUp(t *testing.T) {
	provider := mockBuilder(oauthServer(t)).
		Route("DELETE /dns/zones/example.com/records/1122",
			servermock.Noop().
				WithStatusCode(http.StatusNoContent),
		).
		Build(t)

	provider.recordIDs["abc"] = 1122

	err := provider.CleanUp(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)

	assert.Empty(t, provider.recordIDs)
}
