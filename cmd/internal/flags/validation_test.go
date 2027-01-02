package flags

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestRootFlagsValidation(t *testing.T) {
	testCases := []struct {
		desc     string
		args     []string
		expected string
	}{
		{
			desc: "no filters",
			args: []string{"lego"},
		},
		{
			desc: "account filter",
			args: []string{"lego", "--account-filter", "foo,bar"},
		},
		{
			desc: "certificate filter",
			args: []string{"lego", "--cert-filter", "foo", "--cert-filter", "bar"},
		},
		{
			desc: "renew force with a filter",
			args: []string{"lego", "--renew-force", "--cert-filter", "foo"},
		},
		{
			desc:     "account and certificate filters",
			args:     []string{"lego", "--account-filter", "foo", "--cert-filter", "bar"},
			expected: "please specify either '--account-filter' or '--cert-filter', but not both",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			cmd := &cli.Command{
				Name:   "lego",
				Flags:  CreateRootFlags(),
				Before: RootFlagsValidation,
				Action: func(context.Context, *cli.Command) error { return nil },
			}

			err := cmd.Run(t.Context(), test.args)

			if test.expected == "" {
				require.NoError(t, err)
			} else {
				assert.EqualError(t, err, test.expected)
			}
		})
	}
}

func TestRunFlagsValidation(t *testing.T) {
	testCases := []struct {
		desc     string
		rootArgs []string
		args     []string
		expected string
	}{
		{
			desc: "domains and HTTP challenge",
			args: []string{"-d", "example.com", "--http"},
		},
		{
			desc: "certificate name only",
			args: []string{"--cert.name", "example", "--tls"},
		},
		{
			desc: "CSR",
			args: []string{"--csr", "example.csr", "--dns", "foo"},
		},
		{
			desc: "DNS-PERSIST-01 challenge",
			args: []string{"-d", "example.com", "--dns-persist"},
		},
		{
			desc: "DNS propagation wait",
			args: []string{"-d", "example.com", "--dns", "foo", "--dns.propagation.wait", "10s"},
		},
		{
			desc: "DNS propagation wait with disabled options set to false",
			args: []string{"-d", "example.com", "--dns", "foo", "--dns.propagation.wait", "10s", "--dns.propagation.disable-ans=false"},
		},
		{
			desc:     "config flag",
			rootArgs: []string{"--config", "lego.yml"},
			args:     []string{"-d", "example.com", "--http"},
			expected: "the flag '--config' cannot be used with the 'run' command ",
		},
		{
			desc:     "domains and CSR",
			args:     []string{"-d", "example.com", "--csr", "example.csr", "--http"},
			expected: "please specify either '--domains'/'-d' or '--csr', but not both",
		},
		{
			desc:     "no domains, no CSR, no certificate name",
			args:     []string{"--http"},
			expected: "please specify '--cert.name' and/or '--domains'/'-d' (or '--csr' if you already have a CSR)",
		},
		{
			desc:     "force certificate domains with CSR",
			args:     []string{"--csr", "example.csr", "--force-cert-domains", "--http"},
			expected: "'--force-cert-domains' only works with '--domains'/'-d', '--csr' doesn't support this option",
		},
		{
			desc:     "no challenge",
			args:     []string{"-d", "example.com"},
			expected: "no challenge selected: you must specify at least one challenge: '--http', '--tls', '--dns', '--dns-persist'",
		},
		{
			desc:     "DNS propagation wait and disable ANS",
			args:     []string{"-d", "example.com", "--dns", "foo", "--dns.propagation.wait", "10s", "--dns.propagation.disable-ans"},
			expected: "'--dns.propagation.wait' and '--dns.propagation.disable-ans' are mutually exclusive",
		},
		{
			desc:     "DNS propagation wait and disable RNS",
			args:     []string{"-d", "example.com", "--dns", "foo", "--dns.propagation.wait", "10s", "--dns.propagation.disable-rns"},
			expected: "'--dns.propagation.wait' and '--dns.propagation.disable-rns' are mutually exclusive",
		},
		{
			desc:     "DNS-PERSIST-01 propagation wait and disable ANS",
			args:     []string{"-d", "example.com", "--dns-persist", "--dns-persist.propagation.wait", "10s", "--dns-persist.propagation.disable-ans"},
			expected: "'--dns-persist.propagation.wait' and '--dns-persist.propagation.disable-ans' are mutually exclusive",
		},
		{
			desc:     "DNS-PERSIST-01 propagation wait and disable RNS",
			args:     []string{"-d", "example.com", "--dns-persist", "--dns-persist.propagation.wait", "10s", "--dns-persist.propagation.disable-rns"},
			expected: "'--dns-persist.propagation.wait' and '--dns-persist.propagation.disable-rns' are mutually exclusive",
		},
		{
			desc:     "IPv4 only and IPv6 only",
			args:     []string{"-d", "example.com", "--http", "--ipv4only", "--ipv6only"},
			expected: "cannot specify both '--ipv4only' and '--ipv6only'",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			var called bool

			cmd := &cli.Command{
				Name:  "lego",
				Flags: CreateRootFlags(),
				Commands: []*cli.Command{{
					Name:   "run",
					Flags:  CreateRunFlags(),
					Before: RunFlagsValidation,
					Action: func(context.Context, *cli.Command) error {
						called = true
						return nil
					},
				}},
			}

			args := append([]string{"lego"}, test.rootArgs...)
			args = append(args, "run")
			args = append(args, test.args...)

			err := cmd.Run(t.Context(), args)

			if test.expected == "" {
				require.NoError(t, err)
				assert.True(t, called)
			} else {
				require.EqualError(t, err, test.expected)
				assert.False(t, called)
			}
		})
	}
}
