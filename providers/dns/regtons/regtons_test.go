package regtons

import (
	"testing"

	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/stretchr/testify/require"
)

const envDomain = envNamespace + "DOMAIN"

var envTest = tester.NewEnvTest(EnvToken, EnvLogin, EnvPassword).WithDomain(envDomain)

func TestNewDNSProvider(t *testing.T) {
	testCases := []struct {
		desc     string
		envVars  map[string]string
		expected string
	}{
		{
			desc: "success (REST)",
			envVars: map[string]string{
				EnvToken: "secret",
			},
		},
		{
			desc: "success (SOAP)",
			envVars: map[string]string{
				EnvLogin:    "user123",
				EnvPassword: "pass123",
			},
		},
		{
			desc: "wrong credentials",
			envVars: map[string]string{
				EnvToken:    "secret",
				EnvLogin:    "user123",
				EnvPassword: "pass123",
			},
			expected: "regtons: REGTONS_TOKEN or REGTONS_LOGIN and REGTONS_PASSWORD are mutually exclusive",
		},
		{
			desc: "missing credentials",
			envVars: map[string]string{
				EnvToken:    "",
				EnvLogin:    "",
				EnvPassword: "",
			},
			expected: "regtons: some credentials information are missing: REGTONS_TOKEN or REGTONS_LOGIN and REGTONS_PASSWORD",
		},
		{
			desc: "missing credentials: login",
			envVars: map[string]string{
				EnvLogin:    "",
				EnvPassword: "pass123",
			},
			expected: "regtons: some credentials information are missing: REGTONS_LOGIN",
		},
		{
			desc: "missing credentials: password",
			envVars: map[string]string{
				EnvLogin:    "user123",
				EnvPassword: "",
			},
			expected: "regtons: some credentials information are missing: REGTONS_PASSWORD",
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
				require.NotNil(t, p.prv)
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
		login    string
		password string
		expected string
	}{
		{
			desc:  "success (REST)",
			token: "secret",
		},
		{
			desc:     "success (SOAP)",
			login:    "user123",
			password: "pass123",
		},
		{
			desc:     "credentials missing: login",
			login:    "",
			password: "pass123",
			expected: "regtons: credentials missing",
		},
		{
			desc:     "credentials missing: password",
			login:    "user123",
			password: "",
			expected: "regtons: credentials missing",
		},
		{
			desc:     "credentials missing",
			expected: "regtons: credentials missing",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			config := NewDefaultConfig()
			config.Token = test.token
			config.Login = test.login
			config.Password = test.password

			p, err := NewDNSProviderConfig(config)

			if test.expected == "" {
				require.NoError(t, err)
				require.NotNil(t, p)
				require.NotNil(t, p.prv)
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
