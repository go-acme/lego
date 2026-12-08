package pdns

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_parseEnvMapping(t *testing.T) {
	testCases := []struct {
		desc     string
		environ  []string
		expected map[string]*envNames
	}{
		{
			desc:     "empty",
			environ:  []string{},
			expected: map[string]*envNames{},
		},
		{
			desc: "invalid env",
			environ: []string{
				EnvAPIURL + "_FOO",
			},
			expected: map[string]*envNames{},
		},
		{
			desc: "missing suffix",
			environ: []string{
				EnvAPIURL + "_=x",
			},
			expected: map[string]*envNames{},
		},
		{
			desc: "wrong suffix",
			environ: []string{
				EnvAPIURL + "_-_,|_=x",
			},
			expected: map[string]*envNames{},
		},
		{
			desc: "single suffix",
			environ: []string{
				EnvAPIURL + "_FOO=x",
			},
			expected: map[string]*envNames{
				"foo": {
					suffix:  "FOO",
					host:    "PDNS_API_URL_FOO",
					key:     "",
					server:  "",
					version: "",
				},
			},
		},
		{
			desc: "multiple suffixes",
			environ: []string{
				EnvAPIURL + "_FOO=x",
				EnvAPIURL + "_BAR=x",
			},
			expected: map[string]*envNames{
				"foo": {
					suffix:  "FOO",
					host:    "PDNS_API_URL_FOO",
					key:     "",
					server:  "",
					version: "",
				},
				"bar": {
					suffix:  "BAR",
					host:    "PDNS_API_URL_BAR",
					key:     "",
					server:  "",
					version: "",
				},
			},
		},
		{
			desc: "complex suffix",
			environ: []string{
				EnvAPIURL + "_FOO_BAR_4_2__=x",
			},
			expected: map[string]*envNames{
				"foobar42": {
					suffix:  "FOO_BAR_4_2__",
					host:    "PDNS_API_URL_FOO_BAR_4_2__",
					key:     "",
					server:  "",
					version: "",
				},
			},
		},
		{
			desc: "no suffix + _FILE",
			environ: []string{
				EnvAPIURL + "_FILE=x",
				EnvAPIKey + "_FILE=x",
			},
			expected: map[string]*envNames{},
		},
		{
			desc: "single suffix + _FILE",
			environ: []string{
				EnvAPIURL + "_FOO_FILE=x",
			},
			expected: map[string]*envNames{
				"foo": {
					suffix:  "FOO",
					host:    "PDNS_API_URL_FOO",
					key:     "",
					server:  "",
					version: "",
				},
			},
		},
		{
			desc: "single suffix, mixed with and without _FILE",
			environ: []string{
				EnvAPIURL + "_FOO=x",
				EnvAPIKey + "_FOO_FILE=x",
			},
			expected: map[string]*envNames{
				"foo": {
					suffix:  "FOO",
					host:    "PDNS_API_URL_FOO",
					key:     "PDNS_API_KEY_FOO",
					server:  "",
					version: "",
				},
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			mapping, err := parseEnvMapping(test.environ)
			require.NoError(t, err)

			assert.Equal(t, test.expected, mapping)
		})
	}
}

func Test_parseEnvMapping_error(t *testing.T) {
	environ := []string{
		EnvAPIURL + "_FOO_BAR=x",
		EnvAPIURL + "_FOOBAR=x",
	}

	_, err := parseEnvMapping(environ)
	require.EqualError(t, err, `environment variable names inconsistency: the suffixes "FOO_BAR" and "FOOBAR" produce the same name "foobar"`)
}

func Test_parseEnvMapping_defaults(t *testing.T) {
	testCases := []struct {
		desc     string
		environ  []string
		expected *envNames
	}{
		{
			desc: "only API URL",
			environ: []string{
				EnvAPIURL + "_FOO=x",
			},
			expected: &envNames{
				host:    EnvAPIURL + "_FOO",
				key:     EnvAPIKey,
				server:  EnvServerName,
				version: EnvAPIVersion,
			},
		},
		{
			desc: "only API key",
			environ: []string{
				EnvAPIKey + "_FOO=x",
			},
			expected: &envNames{
				host:    EnvAPIURL + "_FOO",
				key:     EnvAPIKey + "_FOO",
				server:  EnvServerName,
				version: EnvAPIVersion,
			},
		},
		{
			desc: "only server name",
			environ: []string{
				EnvServerName + "_FOO=x",
			},
			expected: &envNames{
				host:    EnvAPIURL + "_FOO",
				key:     EnvAPIKey,
				server:  EnvServerName + "_FOO",
				version: EnvAPIVersion,
			},
		},
		{
			desc: "only API version",
			environ: []string{
				EnvAPIVersion + "_FOO=x",
			},
			expected: &envNames{
				host:    EnvAPIURL + "_FOO",
				key:     EnvAPIKey,
				server:  EnvServerName,
				version: EnvAPIVersion + "_FOO",
			},
		},
		{
			desc: "all",
			environ: []string{
				EnvAPIURL + "_FOO=x",
				EnvAPIKey + "_FOO=x",
				EnvServerName + "_FOO=x",
				EnvAPIVersion + "_FOO=x",
			},
			expected: &envNames{
				host:    EnvAPIURL + "_FOO",
				key:     EnvAPIKey + "_FOO",
				server:  EnvServerName + "_FOO",
				version: EnvAPIVersion + "_FOO",
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			mapping, err := parseEnvMapping(test.environ)
			require.NoError(t, err)

			require.Len(t, mapping, 1)
			require.NotNil(t, mapping["foo"])

			names := mapping["foo"]

			assert.Equalf(t, test.expected.host, names.Host(), "host")
			assert.Equalf(t, test.expected.key, names.Key(), "key")
			assert.Equalf(t, test.expected.server, names.Server(), "server")
			assert.Equalf(t, test.expected.version, names.Version(), "version")
		})
	}
}
