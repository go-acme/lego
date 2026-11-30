package gransy

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDNSProviderConfig(t *testing.T) {
	testCases := []struct {
		desc     string
		config   *Config
		expected string
		rest     bool
	}{
		{
			desc:   "REST",
			config: &Config{Token: "secret"},
			rest:   true,
		},
		{
			desc:   "SOAP",
			config: &Config{Login: "user", Password: "secret"},
		},
		{
			desc:   "REST takes precedence",
			config: &Config{Token: "secret", Login: "user", Password: "secret"},
			rest:   true,
		},
		{
			desc:     "missing credentials",
			config:   &Config{},
			expected: "credentials missing",
		},
		{
			desc:     "SOAP missing password",
			config:   &Config{Login: "user"},
			expected: "credentials missing",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			p, err := NewDNSProviderConfig(test.config, "subreg")

			if test.expected != "" {
				require.EqualError(t, err, test.expected)
				return
			}

			require.NoError(t, err)

			if test.rest {
				assert.IsType(t, &RESTProvider{}, p)
			} else {
				assert.IsType(t, &SOAPProvider{}, p)
			}
		})
	}
}
