package cpanel

import (
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/go-acme/lego/v5/providers/dns/cpanel/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const envDomain = envNamespace + "DOMAIN"

var envTest = tester.NewEnvTest(
	EnvMode,
	EnvUsername,
	EnvToken,
	EnvBaseURL).
	WithDomain(envDomain)

func TestNewDNSProvider(t *testing.T) {
	testCases := []struct {
		desc         string
		envVars      map[string]string
		expected     string
		expectedMode string
	}{
		{
			desc: "success cpanel mode (default)",
			envVars: map[string]string{
				EnvUsername: "user",
				EnvToken:    "secret",
				EnvBaseURL:  "https://example.com",
			},
			expectedMode: "cpanel",
		},
		{
			desc: "success whm mode",
			envVars: map[string]string{
				EnvMode:     "whm",
				EnvUsername: "user",
				EnvToken:    "secret",
				EnvBaseURL:  "https://example.com",
			},
			expectedMode: "whm",
		},
		{
			desc: "missing user",
			envVars: map[string]string{
				EnvToken:   "secret",
				EnvBaseURL: "https://example.com",
			},
			expected: "cpanel: some credentials information are missing: CPANEL_USERNAME",
		},
		{
			desc: "missing token",
			envVars: map[string]string{
				EnvUsername: "user",
				EnvBaseURL:  "https://example.com",
			},
			expected: "cpanel: some credentials information are missing: CPANEL_TOKEN",
		},
		{
			desc: "missing base URL",
			envVars: map[string]string{
				EnvUsername: "user",
				EnvToken:    "secret",
				EnvBaseURL:  "",
			},
			expected: "cpanel: some credentials information are missing: CPANEL_BASE_URL",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			defer envTest.RestoreEnv()

			envTest.ClearEnv()

			envTest.Apply(test.envVars)

			p, err := NewDNSProvider()

			if test.expected == "" {
				assert.Equal(t, test.expectedMode, p.config.Mode)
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
		mode     string
		username string
		token    string
		baseURL  string
		expected string
	}{
		{
			desc:     "success",
			mode:     "whm",
			username: "user",
			token:    "secret",
			baseURL:  "https://example.com",
		},
		{
			desc:     "missing mode",
			username: "user",
			token:    "secret",
			baseURL:  "https://example.com",
			expected: `cpanel: create client error: unsupported mode: ""`,
		},
		{
			desc:     "invalid mode",
			mode:     "test",
			username: "user",
			token:    "secret",
			baseURL:  "https://example.com",
			expected: `cpanel: create client error: unsupported mode: "test"`,
		},
		{
			desc:     "missing username",
			mode:     "whm",
			username: "",
			token:    "secret",
			baseURL:  "https://example.com",
			expected: "cpanel: some credentials information are missing",
		},
		{
			desc:     "missing token",
			mode:     "whm",
			username: "user",
			token:    "",
			baseURL:  "https://example.com",
			expected: "cpanel: some credentials information are missing",
		},
		{
			desc:     "missing base URL",
			mode:     "whm",
			username: "user",
			token:    "secret",
			baseURL:  "",
			expected: "cpanel: server information are missing",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			config := NewDefaultConfig()
			config.Mode = test.mode
			config.Username = test.username
			config.Token = test.token
			config.BaseURL = test.baseURL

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

func Test_getZoneSerial(t *testing.T) {
	zones := []shared.ZoneRecord{
		{
			Type:      "comment",
			LineIndex: 1,
			TextB64:   "OyBab25lIGZpbGUgZm9yIGV4YW1wbGUuY29t",
		},
		{
			Type:      "control",
			LineIndex: 2,
			TextB64:   "JFRUTCAxNDQwMA==",
		},
		{
			DNameB64:   "ZXhhbXBsZS5jb20u",
			LineIndex:  4,
			RecordType: "NS",
			Type:       "record",
			TTL:        86400,
			DataB64:    []string{"YWxsMS5kbnNyb3VuZHJvYmluLm5ldC4="},
		},
		{
			DataB64: []string{
				"YWxsMS5kbnNyb3VuZHJvYmluLm5ldC4=",
				"ZW1haWwuaXB4Y29yZS5jb20u",
				"MjAyNDAyMDQwOQ==",
				"MzYwMA==",
				"MTgwMA==",
				"MTIwOTYwMA==",
				"ODY0MDA=",
			},
			RecordType: "SOA",
			Type:       "record",
			TTL:        86400,
			LineIndex:  3,
			DNameB64:   "ZXhhbXBsZS5jb20u",
		},
		{
			RecordType: "A",
			Type:       "record",
			TTL:        3600,
			DataB64:    []string{"MTAuMTAuMTAuMTA="},
			LineIndex:  9,
			DNameB64:   "ZXhhbXBsZS5jb20u",
		},
	}

	serial, err := getZoneSerial("example.com.", zones)
	require.NoError(t, err)

	assert.EqualValues(t, 2024020409, serial)
}

func Test_getZoneSerial_error(t *testing.T) {
	zones := []shared.ZoneRecord{
		{
			Type:      "comment",
			LineIndex: 1,
			TextB64:   "OyBab25lIGZpbGUgZm9yIGV4YW1wbGUuY29t",
		},
		{
			Type:      "control",
			LineIndex: 2,
			TextB64:   "JFRUTCAxNDQwMA==",
		},
		{
			DNameB64:   "ZXhhbXBsZS5jb20u",
			LineIndex:  4,
			RecordType: "NS",
			Type:       "record",
			TTL:        86400,
			DataB64:    []string{"YWxsMS5kbnNyb3VuZHJvYmluLm5ldC4="},
		},
		{
			DataB64: []string{
				"YWxsMS5kbnNyb3VuZHJvYmluLm5ldC4=",
				"ZW1haWwuaXB4Y29yZS5jb20u",
				"MjAyNDAyMDQwOQ==",
				"MzYwMA==",
				"MTgwMA==",
				"MTIwOTYwMA==",
				"ODY0MDA=",
			},
			RecordType: "SOA",
			Type:       "record",
			TTL:        86400,
			LineIndex:  3,
			DNameB64:   "ZXhhbXBsZS5vcmcu",
		},
		{
			RecordType: "A",
			Type:       "record",
			TTL:        3600,
			DataB64:    []string{"MTAuMTAuMTAuMTA="},
			LineIndex:  9,
			DNameB64:   "ZXhhbXBsZS5jb20u",
		},
	}

	serial, err := getZoneSerial("example.com.", zones)
	require.Error(t, err)

	assert.EqualValues(t, 0, serial)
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

	time.Sleep(1 * time.Second)

	err = provider.CleanUp(t.Context(), envTest.GetDomain(), "", "123d==")
	require.NoError(t, err)
}

func mockBuilder(mode, authorization string) *servermock.Builder[*DNSProvider] {
	return servermock.NewBuilder(
		func(server *httptest.Server) (*DNSProvider, error) {
			config := NewDefaultConfig()
			config.Mode = mode
			config.Username = "user"
			config.Token = "secret"
			config.BaseURL = server.URL
			config.HTTPClient = server.Client()

			return NewDNSProviderConfig(config)
		},
		servermock.CheckHeader().
			WithJSONHeaders().
			WithAuthorization(authorization),
	)
}

func TestDNSProvider_Present(t *testing.T) {
	testCases := []struct {
		desc    string
		builder *servermock.Builder[*DNSProvider]
	}{
		{
			desc: "cpanel",
			builder: mockBuilder("cpanel", "cpanel user:secret").
				Route("GET /execute/DNS/parse_zone",
					servermock.ResponseFromFixture("cpanel_zone-info_present.json"),
					servermock.CheckQueryParameter().Strict().
						With("zone", "example.com"),
				).
				Route("GET /execute/DNS/mass_edit_zone",
					servermock.ResponseFromFile(fromInternalFile("cpanel", "update-zone.json")),
					servermock.CheckQueryParameter().Strict().
						WithJSONFile("add", fromInternalFile("cpanel", "update-zone-query-add.json")).
						With("serial", "123456").
						With("zone", "example.com"),
				),
		},
		{
			desc: "whm",
			builder: mockBuilder("whm", "whm user:secret").
				Route("GET /json-api/parse_dns_zone",
					servermock.ResponseFromFixture("whm_zone-info_present.json"),
					servermock.CheckQueryParameter().Strict().
						With("api.version", "1").
						With("zone", "example.com"),
				).
				Route("GET /json-api/mass_edit_dns_zone",
					servermock.ResponseFromFile(fromInternalFile("whm", "update-zone.json")),
					servermock.CheckQueryParameter().Strict().
						With("api.version", "1").
						WithJSONFile("add", fromInternalFile("whm", "update-zone-query-add.json")).
						With("serial", "123456").
						With("zone", "example.com"),
				),
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			provider := test.builder.Build(t)

			err := provider.Present(t.Context(), "example.com", "", "123d==")
			require.NoError(t, err)
		})
	}
}

func TestDNSProvider_CleanUp(t *testing.T) {
	testCases := []struct {
		desc    string
		builder *servermock.Builder[*DNSProvider]
	}{
		{
			desc: "cpanel",
			builder: mockBuilder("cpanel", "cpanel user:secret").
				Route("GET /execute/DNS/parse_zone",
					servermock.ResponseFromFixture("cpanel_zone-info_cleanup.json"),
					servermock.CheckQueryParameter().Strict().
						With("zone", "example.com"),
				).
				Route("GET /execute/DNS/mass_edit_zone",
					servermock.ResponseFromFile(fromInternalFile("cpanel", "update-zone.json")),
					servermock.CheckQueryParameter().Strict().
						With("remove", "9").
						With("serial", "123456").
						With("zone", "example.com"),
				),
		},
		{
			desc: "whm",
			builder: mockBuilder("whm", "whm user:secret").
				Route("GET /json-api/parse_dns_zone",
					servermock.ResponseFromFixture("whm_zone-info_cleanup.json"),
					servermock.CheckQueryParameter().Strict().
						With("api.version", "1").
						With("zone", "example.com"),
				).
				Route("GET /json-api/mass_edit_dns_zone",
					servermock.ResponseFromFile(fromInternalFile("whm", "update-zone.json")),
					servermock.CheckQueryParameter().Strict().
						With("api.version", "1").
						With("remove", "9").
						With("serial", "123456").
						With("zone", "example.com"),
				),
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			provider := test.builder.Build(t)

			err := provider.CleanUp(t.Context(), "example.com", "", "123d==")
			require.NoError(t, err)
		})
	}
}

func fromInternalFile(mode, filename string) string {
	return filepath.Join("internal", mode, "fixtures", filename)
}
