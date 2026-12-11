package euserv

import (
	"net/http/httptest"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/go-acme/lego/v5/providers/dns/euserv/internal"
	"github.com/stretchr/testify/require"
)

const envDomain = envNamespace + "DOMAIN"

var envTest = tester.NewEnvTest(
	EnvEmail,
	EnvPassword,
	EnvOrderID,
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
				EnvEmail:    "email@example.com",
				EnvPassword: "secret",
				EnvOrderID:  "orderA",
			},
		},
		{
			desc: "missing email",
			envVars: map[string]string{
				EnvEmail:    "",
				EnvPassword: "secret",
				EnvOrderID:  "orderA",
			},
			expected: "euserv: some credentials information are missing: EUSERV_EMAIL",
		},
		{
			desc: "missing password",
			envVars: map[string]string{
				EnvEmail:    "email@example.com",
				EnvPassword: "",
				EnvOrderID:  "orderA",
			},
			expected: "euserv: some credentials information are missing: EUSERV_PASSWORD",
		},
		{
			desc: "missing order ID",
			envVars: map[string]string{
				EnvEmail:    "email@example.com",
				EnvPassword: "secret",
				EnvOrderID:  "",
			},
			expected: "euserv: some credentials information are missing: EUSERV_ORDER_ID",
		},
		{
			desc:     "missing credentials",
			envVars:  map[string]string{},
			expected: "euserv: some credentials information are missing: EUSERV_EMAIL,EUSERV_PASSWORD,EUSERV_ORDER_ID",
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
		email    string
		password string
		orderID  string
		expected string
	}{
		{
			desc:     "success",
			email:    "email@example.com",
			password: "secret",
			orderID:  "orderA",
		},
		{
			desc:     "missing email",
			email:    "",
			password: "secret",
			orderID:  "orderA",
			expected: "euserv: credentials missing",
		},
		{
			desc:     "missing password",
			email:    "email@example.com",
			password: "",
			orderID:  "orderA",
			expected: "euserv: credentials missing",
		},
		{
			desc:     "missing order ID",
			email:    "email@example.com",
			password: "secret",
			orderID:  "",
			expected: "euserv: credentials missing",
		},
		{
			desc:     "missing credentials",
			expected: "euserv: credentials missing",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			config := NewDefaultConfig()
			config.Email = test.email
			config.Password = test.password
			config.OrderID = test.orderID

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

func mockBuilder(identifier *internal.Identifier) *servermock.Builder[*DNSProvider] {
	return servermock.NewBuilder(
		func(server *httptest.Server) (*DNSProvider, error) {
			config := NewDefaultConfig()
			config.Email = "email@example.com"
			config.Password = "secret"
			config.OrderID = "orderA"
			config.HTTPClient = server.Client()

			p, err := NewDNSProviderConfig(config)
			if err != nil {
				return nil, err
			}

			p.client.BaseURL = server.URL

			p.identifier = identifier

			return p, nil
		},
	)
}

func mockIdentifier(t *testing.T) *internal.Identifier {
	t.Helper()

	return servermock.NewBuilder(
		func(server *httptest.Server) (*internal.Identifier, error) {
			identifier, err := internal.NewIdentifier("email@example.com", "secret", "orderA")
			if err != nil {
				return nil, err
			}

			identifier.HTTPClient = server.Client()
			identifier.BaseURL = server.URL

			return identifier, nil
		}).
		Route("GET /",
			servermock.SubQueryRoutes().
				Route("subaction", "",
					servermock.ResponseFromInternal("session.json"),
					servermock.CheckQueryParameter().Strict().
						With("lang_id", "2").
						With("method", "json"),
				).
				Route("subaction", "login",
					servermock.ResponseFromInternal("login.json"),
					servermock.CheckQueryParameter().Strict().
						With("subaction", "login").
						With("email", "email@example.com").
						With("password", "secret").
						With("ord_id", "orderA").
						With("api_version", "2.14.2-0").
						With("sess_id", "cd52d8bc00c7ad0ec14abcd8d6f9fd1e1010052291546606942").
						With("lang_id", "2").
						With("method", "json"),
				).
				Route("subaction", "logout",
					servermock.ResponseFromInternal("logout.json"),
					servermock.CheckQueryParameter().Strict().
						With("action", "logout").
						With("sess_id", "cd52d8bc00c7ad0ec14abcd8d6f9fd1e1010052291546606942").
						With("lang_id", "2").
						With("method", "json"),
				),
		).
		Build(t)
}

func TestDNSProvider_Present(t *testing.T) {
	provider := mockBuilder(mockIdentifier(t)).
		Route("GET /",
			servermock.SubQueryRoutes().
				Route("subaction", "choose_order",
					servermock.ResponseFromInternal("choose_order.json"),
					servermock.CheckQueryParameter().Strict().
						With("subaction", "choose_order").
						With("ord_no", "orderA").
						With("sess_id", "cd52d8bc00c7ad0ec14abcd8d6f9fd1e1010052291546606942").
						With("lang_id", "2").
						With("method", "json"),
				).
				Route("subaction", "kc2_domain_dns_get_records",
					servermock.ResponseFromInternal("dns_get_records.json"),
					servermock.CheckQueryParameter().Strict().
						With("subaction", "kc2_domain_dns_get_records").
						With("dns_records_load_keyword", "example.com.").
						With("sess_id", "cd52d8bc00c7ad0ec14abcd8d6f9fd1e1010052291546606942").
						With("lang_id", "2").
						With("method", "json"),
				).
				Route("subaction", "kc2_domain_dns_set",
					servermock.ResponseFromInternal("dns_set.json"),
					servermock.CheckQueryParameter().Strict().
						With("subaction", "kc2_domain_dns_set").
						With("dom_id", "1234").
						With("subdomain", "_acme-challenge").
						With("content", "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY").
						With("type", "TXT").
						With("ttl", "120").
						With("sess_id", "cd52d8bc00c7ad0ec14abcd8d6f9fd1e1010052291546606942").
						With("lang_id", "2").
						With("method", "json"),
				),
		).
		Build(t)

	err := provider.Present(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)
}

func TestDNSProvider_CleanUp(t *testing.T) {
	provider := mockBuilder(mockIdentifier(t)).
		Route("GET /",
			servermock.SubQueryRoutes().
				Route("subaction", "choose_order",
					servermock.ResponseFromInternal("choose_order.json"),
					servermock.CheckQueryParameter().Strict().
						With("subaction", "choose_order").
						With("ord_no", "orderA").
						With("sess_id", "cd52d8bc00c7ad0ec14abcd8d6f9fd1e1010052291546606942").
						With("lang_id", "2").
						With("method", "json"),
				).
				Route("subaction", "kc2_domain_dns_get_records",
					servermock.ResponseFromInternal("dns_get_records_existing.json"),
					servermock.CheckQueryParameter().Strict().
						With("subaction", "kc2_domain_dns_get_records").
						With("dns_records_load_content", "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY").
						With("dns_records_load_type", "TXT").
						With("sess_id", "cd52d8bc00c7ad0ec14abcd8d6f9fd1e1010052291546606942").
						With("lang_id", "2").
						With("method", "json"),
				).
				Route("subaction", "kc2_domain_dns_remove",
					servermock.ResponseFromInternal("dns_remove.json"),
					servermock.CheckQueryParameter().Strict().
						With("subaction", "kc2_domain_dns_remove").
						With("dns_record_id", "15654").
						With("sess_id", "cd52d8bc00c7ad0ec14abcd8d6f9fd1e1010052291546606942").
						With("lang_id", "2").
						With("method", "json"),
				),
		).
		Build(t)

	err := provider.CleanUp(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)
}
