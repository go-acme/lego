package cloudruevolution

import (
	"context"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/go-acme/lego/v5/providers/dns/cloudruevolution/internal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const envDomain = envNamespace + "DOMAIN"

var envTest = tester.NewEnvTest(EnvKeyID, EnvSecret, EnvProjectID).WithDomain(envDomain)

func TestNewDNSProvider(t *testing.T) {
	testCases := []struct {
		desc     string
		envVars  map[string]string
		expected string
	}{
		{
			desc: "success",
			envVars: map[string]string{
				EnvKeyID:     "user",
				EnvSecret:    "secret",
				EnvProjectID: "xxx",
			},
		},
		{
			desc: "missing key ID",
			envVars: map[string]string{
				EnvKeyID:     "",
				EnvSecret:    "secret",
				EnvProjectID: "xxx",
			},
			expected: "cloudruevolution: some credentials information are missing: CLOUDRU_EVOLUTION_KEY_ID",
		},
		{
			desc: "missing secret",
			envVars: map[string]string{
				EnvKeyID:     "user",
				EnvSecret:    "",
				EnvProjectID: "xxx",
			},
			expected: "cloudruevolution: some credentials information are missing: CLOUDRU_EVOLUTION_SECRET",
		},
		{
			desc: "missing project ID",
			envVars: map[string]string{
				EnvKeyID:     "user",
				EnvSecret:    "secret",
				EnvProjectID: "",
			},
			expected: "cloudruevolution: some credentials information are missing: CLOUDRU_EVOLUTION_PROJECT_ID",
		},
		{
			desc:     "missing credentials",
			envVars:  map[string]string{},
			expected: "cloudruevolution: some credentials information are missing: CLOUDRU_EVOLUTION_KEY_ID,CLOUDRU_EVOLUTION_SECRET,CLOUDRU_EVOLUTION_PROJECT_ID",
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
		desc      string
		keyID     string
		secret    string
		projectID string
		expected  string
	}{
		{
			desc:      "success",
			keyID:     "user",
			secret:    "secret",
			projectID: "xxx",
		},
		{
			desc:     "missing credentials",
			expected: "cloudruevolution: credentials missing",
		},
		{
			desc:      "missing key ID",
			secret:    "secret",
			projectID: "xxx",
			expected:  "cloudruevolution: credentials missing",
		},
		{
			desc:      "missing secret",
			keyID:     "user",
			projectID: "xxx",
			expected:  "cloudruevolution: credentials missing",
		},
		{
			desc:     "missing project ID",
			keyID:    "user",
			secret:   "secret",
			expected: "cloudruevolution: credentials missing",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			config := NewDefaultConfig()
			config.KeyID = test.keyID
			config.Secret = test.secret
			config.ProjectID = test.projectID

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
			config.KeyID = "user"
			config.Secret = "secret"
			config.ProjectID = "xxx"
			config.HTTPClient = server.Client()
			config.PollingInterval = 10 * time.Millisecond

			tokenSource, err := internal.NewTokenSource(context.Background(), config.KeyID, config.Secret)
			if err != nil {
				return nil, err
			}

			tokenSource.BaseURL, _ = url.Parse(server.URL)
			tokenSource.HTTPClient = server.Client()

			p, err := newDNSProviderConfig(config, tokenSource)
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
			servermock.ResponseFromInternal("auth.json"),
			servermock.CheckRequestJSONBodyFromInternal("auth-request.json"),
		).
		Route("GET /v1/publicZones",
			servermock.ResponseFromInternal("zones.json"),
			servermock.CheckQueryParameter().Strict().
				With("projectId", "xxx"),
			servermock.CheckHeader().
				WithAuthorization("Bearer secrettoken"),
		).
		Route("POST /v1/publicRecordsSole",
			servermock.ResponseFromInternal("operation-pending.json"),
			servermock.CheckRequestJSONBodyFromInternal("record-request.json"),
			servermock.CheckHeader().
				WithAuthorization("Bearer secrettoken"),
		).
		Route("GET /v1/operations/7f2c1d0e-3a4b-4c5d-8e9f-0a1b2c3d4e5f",
			servermock.ResponseFromInternal("operation.json"),
			servermock.CheckHeader().
				WithAuthorization("Bearer secrettoken"),
		).
		Build(t)

	err := provider.Present(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)

	assert.Equal(t, map[string]string{"abc": "9b8a7c6d-5e4f-4a3b-2c1d-0e9f8a7b6c5d"}, provider.recordIDs)
}

func TestDNSProvider_CleanUp(t *testing.T) {
	provider := mockBuilder().
		Route("POST /auth/token",
			servermock.ResponseFromInternal("auth.json"),
			servermock.CheckRequestJSONBodyFromInternal("auth-request.json"),
		).
		Route("DELETE /v1/publicRecordsSole/9b8a7c6d-5e4f-4a3b-2c1d-0e9f8a7b6c5d",
			servermock.ResponseFromInternal("operation.json"),
			servermock.CheckHeader().
				WithAuthorization("Bearer secrettoken"),
		).
		Build(t)

	provider.recordIDs["abc"] = "9b8a7c6d-5e4f-4a3b-2c1d-0e9f8a7b6c5d"

	err := provider.CleanUp(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)

	assert.Empty(t, provider.recordIDs)
}
