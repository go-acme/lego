package corenetworks

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/require"
)

const envDomain = envNamespace + "DOMAIN"

var envTest = tester.NewEnvTest(EnvLogin, EnvPassword).WithDomain(envDomain)

func TestNewDNSProvider(t *testing.T) {
	testCases := []struct {
		desc     string
		envVars  map[string]string
		expected string
	}{
		{
			desc: "success",
			envVars: map[string]string{
				EnvLogin:    "user",
				EnvPassword: "secret",
			},
		},
		{
			desc: "missing login",
			envVars: map[string]string{
				EnvPassword: "secret",
			},
			expected: "corenetworks: some credentials information are missing: CORENETWORKS_LOGIN",
		},
		{
			desc: "missing password",
			envVars: map[string]string{
				EnvLogin: "user",
			},
			expected: "corenetworks: some credentials information are missing: CORENETWORKS_PASSWORD",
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
		desc     string
		login    string
		password string
		expected string
	}{
		{
			desc:     "success",
			login:    "user",
			password: "secret",
		},
		{
			desc:     "missing login",
			password: "secret",
			expected: "corenetworks: credentials missing",
		},
		{
			desc:     "missing password",
			login:    "user",
			expected: "corenetworks: credentials missing",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			config := NewDefaultConfig()
			config.Login = test.login
			config.Password = test.password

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

func mockBuilder() *servermock.Builder[*DNSProvider] {
	return servermock.NewBuilder(
		func(server *httptest.Server) (*DNSProvider, error) {
			config := NewDefaultConfig()
			config.Login = "user"
			config.Password = "secret"
			config.HTTPClient = server.Client()

			p, err := NewDNSProviderConfig(config)
			if err != nil {
				return nil, err
			}

			p.client.BaseURL, _ = url.Parse(server.URL)

			return p, nil
		},
		servermock.CheckHeader().
			WithJSONHeaders(),
	)
}

func TestDNSProvider_Present(t *testing.T) {
	provider := mockBuilder().
		Route("POST /auth/token",
			servermock.ResponseFromInternal("auth_token.json"),
		).
		Route("POST /dnszones/example.com/records/",
			servermock.Noop().
				WithStatusCode(http.StatusNoContent),
			servermock.CheckHeader().
				WithAuthorization("Bearer authsecret"),
			servermock.CheckRequestJSONBodyFromInternal("dnszones_records_add-request.json"),
		).
		Route("POST /dnszones/example.com/records/commit",
			servermock.Noop(),
			servermock.CheckHeader().
				WithAuthorization("Bearer authsecret"),
		).
		Build(t)

	err := provider.Present(t.Context(), "example.com", "", "123d==")
	require.NoError(t, err)
}

func TestDNSProvider_CleanUp(t *testing.T) {
	provider := mockBuilder().
		Route("POST /auth/token",
			servermock.ResponseFromInternal("auth_token.json"),
		).
		Route("POST /dnszones/example.com/records/delete",
			servermock.Noop(),
			servermock.CheckHeader().
				WithAuthorization("Bearer authsecret"),
			servermock.CheckRequestJSONBodyFromInternal("dnszones_records_delete-request.json"),
		).
		Route("POST /dnszones/example.com/records/commit",
			servermock.Noop(),
			servermock.CheckHeader().
				WithAuthorization("Bearer authsecret"),
		).
		Build(t)

	err := provider.CleanUp(t.Context(), "example.com", "", "123d==")
	require.NoError(t, err)
}
