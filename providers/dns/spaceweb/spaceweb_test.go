package spaceweb

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/go-acme/lego/v5/providers/dns/spaceweb/internal"
	"github.com/stretchr/testify/require"
)

const envDomain = envNamespace + "DOMAIN"

var envTest = tester.NewEnvTest(EnvLogin, EnvPassword, EnvTOTPSecret).WithDomain(envDomain)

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
			desc: "success with TOTP secret",
			envVars: map[string]string{
				EnvLogin:      "user",
				EnvPassword:   "secret",
				EnvTOTPSecret: "JBSWY3DPEHPK3PXP",
			},
		},
		{
			desc: "missing login",
			envVars: map[string]string{
				EnvPassword: "secret",
			},
			expected: "spaceweb: some credentials information are missing: SPACEWEB_LOGIN",
		},
		{
			desc: "missing password",
			envVars: map[string]string{
				EnvLogin: "user",
			},
			expected: "spaceweb: some credentials information are missing: SPACEWEB_PASSWORD",
		},
		{
			desc:     "missing credentials",
			envVars:  map[string]string{},
			expected: "spaceweb: some credentials information are missing: SPACEWEB_LOGIN,SPACEWEB_PASSWORD",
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
			expected: "spaceweb: credentials missing",
		},
		{
			desc:     "missing password",
			login:    "user",
			expected: "spaceweb: credentials missing",
		},
		{
			desc:     "missing credentials",
			expected: "spaceweb: credentials missing",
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
	).
		Route("POST /notAuthorized/",
			servermock.ResponseFromInternal("getToken.json"),
			servermock.CheckRequestJSONBodyFromInternal("getToken-request.json"),
		)
}

func TestDNSProvider_Present(t *testing.T) {
	provider := mockBuilder().
		Route("POST /domains/dns",
			servermock.ResponseFromInternal("editTxt.json"),
			servermock.CheckHeader().
				WithAuthorization("Bearer hdlhcdkd0bid6c29fhfu1s7123.202357ec-d5ca-4a0a-846c-2dabe0266ef4"),
			servermock.CheckRequestJSONBodyFromInternal("editTxt-add-request.json"),
		).
		Build(t)

	err := provider.Present(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)
}

func TestDNSProvider_CleanUp(t *testing.T) {
	provider := mockBuilder().
		Route("POST /domains/dns",
			servermock.SubRoutes(extractRPCRequest).
				Route(matchRPCMethod("info"),
					servermock.ResponseFromInternal("info.json"),
					servermock.CheckRequestJSONBodyFromInternal("info-request.json"),
				).
				Route(matchRPCMethod("editTxt"),
					servermock.ResponseFromInternal("editTxt.json"),
					servermock.CheckRequestJSONBodyFromInternal("editTxt-del-request.json"),
				),
			servermock.CheckHeader().
				WithAuthorization("Bearer hdlhcdkd0bid6c29fhfu1s7123.202357ec-d5ca-4a0a-846c-2dabe0266ef4"),
		).
		Build(t)

	err := provider.CleanUp(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)
}

func TestDNSProvider_CleanUp_notFound(t *testing.T) {
	provider := mockBuilder().
		Route("POST /domains/dns",
			servermock.ResponseFromInternal("info.json"),
			servermock.CheckRequestJSONBodyFromInternal("info-request.json"),
		).
		Build(t)

	err := provider.CleanUp(t.Context(), "example.com", "abc", "other")
	require.EqualError(t, err, `spaceweb: TXT record not found for "_acme-challenge.example.com."`)
}

func extractRPCRequest(req *http.Request) (*internal.APIRequest, error) {
	raw, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}

	req.Body = io.NopCloser(bytes.NewReader(raw))

	rpcReq := &internal.APIRequest{}

	err = json.Unmarshal(raw, rpcReq)
	if err != nil {
		return nil, err
	}

	return rpcReq, nil
}

func matchRPCMethod(method string) servermock.RouteMatcher[*internal.APIRequest] {
	return func(req *internal.APIRequest) bool {
		return req.Method == method
	}
}
