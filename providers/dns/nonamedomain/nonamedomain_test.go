package nonamedomain

import (
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/require"
)

const envDomain = envNamespace + "DOMAIN"

var envTest = tester.NewEnvTest(EnvUsername, EnvPassword).WithDomain(envDomain)

func TestNewDNSProvider(t *testing.T) {
	testCases := []struct {
		desc     string
		envVars  map[string]string
		expected string
	}{
		{
			desc: "success",
			envVars: map[string]string{
				EnvUsername: "user",
				EnvPassword: "secret",
			},
		},
		{
			desc: "missing username",
			envVars: map[string]string{
				EnvPassword: "secret",
			},
			expected: "nonamedomain: some credentials information are missing: NONAMEDOMAIN_USERNAME",
		},
		{
			desc: "missing password",
			envVars: map[string]string{
				EnvUsername: "user",
			},
			expected: "nonamedomain: some credentials information are missing: NONAMEDOMAIN_PASSWORD",
		},
		{
			desc:     "missing credentials",
			envVars:  map[string]string{},
			expected: "nonamedomain: some credentials information are missing: NONAMEDOMAIN_USERNAME,NONAMEDOMAIN_PASSWORD",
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
		username string
		password string
		expected string
	}{
		{
			desc:     "success",
			username: "user",
			password: "secret",
		},
		{
			desc:     "missing username",
			password: "secret",
			expected: "nonamedomain: credentials missing",
		},
		{
			desc:     "missing password",
			username: "user",
			expected: "nonamedomain: credentials missing",
		},
		{
			desc:     "missing credentials",
			expected: "nonamedomain: credentials missing",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			config := NewDefaultConfig()
			config.Username = test.username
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
			config.Username = "user"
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
		Route("POST /pub/account/authentication",
			servermock.ResponseFromInternal("authentication.json"),
			servermock.CheckRequestJSONBodyFromInternal("authentication-request.json"),
		).
		Route("PUT /tapi/domain/example.com",
			servermock.ResponseFromInternal("create_record.json"),
			servermock.CheckRequestJSONBodyFromInternal("create_record-request.json"),
			servermock.CheckHeader().
				With("MonsterToken", "secret-token"),
		).
		Build(t)

	err := provider.Present(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)
}

func TestDNSProvider_CleanUp(t *testing.T) {
	provider := mockBuilder().
		Route("POST /pub/account/authentication",
			servermock.ResponseFromInternal("authentication.json"),
			servermock.CheckRequestJSONBodyFromInternal("authentication-request.json"),
		).
		Route("GET /tapi/domain/example.com",
			servermock.ResponseFromInternal("records.json"),
			servermock.CheckHeader().
				With("MonsterToken", "secret-token"),
		).
		Route("DELETE /tapi/domain/example.com/abcdefghijklmnopqrstuvwxyz0123456789",
			servermock.ResponseFromInternal("delete_record.json"),
			servermock.CheckHeader().
				With("MonsterToken", "secret-token"),
		).
		Build(t)

	err := provider.CleanUp(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)
}

func TestDNSProvider_CleanUp_notFound(t *testing.T) {
	provider := mockBuilder().
		Route("POST /pub/account/authentication",
			servermock.ResponseFromInternal("authentication.json"),
			servermock.CheckRequestJSONBodyFromInternal("authentication-request.json"),
		).
		Route("GET /tapi/domain/example.com",
			servermock.ResponseFromInternal("records.json"),
			servermock.CheckHeader().
				With("MonsterToken", "secret-token"),
		).
		Build(t)

	err := provider.CleanUp(t.Context(), "example.com", "abc", "unknown")
	require.EqualError(t, err, `nonamedomain: TXT record not found for "_acme-challenge.example.com."`)
}
