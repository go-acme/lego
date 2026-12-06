package easydns

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const envDomain = envNamespace + "DOMAIN"

var envTest = tester.NewEnvTest(
	EnvEndpoint,
	EnvToken,
	EnvKey).
	WithDomain(envDomain)

func mockBuilder() *servermock.Builder[*DNSProvider] {
	return servermock.NewBuilder(
		func(server *httptest.Server) (*DNSProvider, error) {
			endpoint, err := url.Parse(server.URL)
			if err != nil {
				return nil, err
			}

			config := NewDefaultConfig()
			config.Token = "TOKEN"
			config.Key = "SECRET"
			config.Endpoint = endpoint
			config.HTTPClient = server.Client()

			return NewDNSProviderConfig(config)
		},
		servermock.CheckHeader().
			WithJSONHeaders().
			WithAuthorization("Basic VE9LRU46U0VDUkVU"),
		servermock.CheckQueryParameter().Strict().
			With("format", "json"),
	)
}

func TestNewDNSProvider(t *testing.T) {
	testCases := []struct {
		desc     string
		envVars  map[string]string
		expected string
	}{
		{
			desc: "success",
			envVars: map[string]string{
				EnvToken: "TOKEN",
				EnvKey:   "SECRET",
			},
		},
		{
			desc: "missing token",
			envVars: map[string]string{
				EnvKey: "SECRET",
			},
			expected: "easydns: some credentials information are missing: EASYDNS_TOKEN",
		},
		{
			desc: "missing key",
			envVars: map[string]string{
				EnvToken: "TOKEN",
			},
			expected: "easydns: some credentials information are missing: EASYDNS_KEY",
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
		config   *Config
		expected string
	}{
		{
			desc: "success",
			config: &Config{
				Token: "TOKEN",
				Key:   "KEY",
			},
		},
		{
			desc:     "nil config",
			config:   nil,
			expected: "easydns: the configuration of the DNS provider is nil",
		},
		{
			desc: "missing token",
			config: &Config{
				Key: "KEY",
			},
			expected: "easydns: the API token is missing",
		},
		{
			desc: "missing key",
			config: &Config{
				Token: "TOKEN",
			},
			expected: "easydns: the API key is missing",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			p, err := NewDNSProviderConfig(test.config)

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

func TestDNSProvider_Present(t *testing.T) {
	provider := mockBuilder().
		Route("GET /zones/records/all/example.com",
			servermock.ResponseFromInternal("list_zones.json"),
			servermock.CheckQueryParameter().Strict().
				With("format", "json"),
		).
		Route("PUT /zones/records/add/example.com/TXT",
			servermock.ResponseFromInternal("add_record.json"),
			servermock.CheckRequestJSONBodyFromInternal("add_record-request.json"),
		).
		Build(t)

	err := provider.Present(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)

	assert.Equal(t, map[string]string{"_acme-challenge.example.com.|ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY": "123456789"}, provider.recordIDs)
}

func TestDNSProvider_Cleanup_WhenRecordIdNotSet_NoOp(t *testing.T) {
	provider := mockBuilder().
		Route("GET /zones/records/all/_acme-challenge.example.com",
			servermock.ResponseFromInternal("list_zones.json"),
		).
		Build(t)

	err := provider.CleanUp(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)

	assert.Empty(t, provider.recordIDs)
}

func TestDNSProvider_Cleanup_WhenRecordIdSet_DeletesTxtRecord(t *testing.T) {
	provider := mockBuilder().
		Route("GET /zones/records/all/_acme-challenge.example.com",
			servermock.ResponseFromInternal("list_zones.json"),
		).
		Route("DELETE /zones/records/_acme-challenge.example.com/123456",
			servermock.ResponseFromInternal("delete_record.json"),
		).
		Build(t)

	// FIXME
	provider.recordIDs["_acme-challenge.example.com.|ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY"] = "123456"

	err := provider.CleanUp(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)

	assert.Empty(t, provider.recordIDs)
}

func TestDNSProvider_Cleanup_WhenHttpError_ReturnsError(t *testing.T) {
	errorMessage := `{
		"error": {
			"code": 406,
			"message": "Provided id is invalid or you do not have permission to access it."
		}
	}`

	provider := mockBuilder().
		Route("GET /zones/records/all/example.com",
			servermock.ResponseFromInternal("list_zones.json"),
		).
		Route("DELETE /zones/records/example.com/123456",
			servermock.RawStringResponse(errorMessage). // FIXME
				WithStatusCode(http.StatusNotAcceptable),
		).
		Build(t)

	provider.recordIDs["_acme-challenge.example.com.|ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY"] = "123456"

	err := provider.CleanUp(t.Context(), "example.com", "abc", "123d==")

	expectedError := fmt.Sprintf("easydns: unexpected status code: [status code: 406] body: %v", errorMessage)
	require.EqualError(t, err, expectedError)

	assert.Equal(t, map[string]string{"_acme-challenge.example.com.|ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY": "123456"}, provider.recordIDs)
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
