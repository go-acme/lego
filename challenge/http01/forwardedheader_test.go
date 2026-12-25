package http01

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_parseForwardedHeader(t *testing.T) {
	testCases := []struct {
		desc     string
		value    string
		expected []map[string]string
		wantErr  string
	}{
		{
			desc:  "RFC obfuscated",
			value: `for="_gazonk"`,
			expected: []map[string]string{
				{"for": "_gazonk"},
			},
		},
		{
			desc:  "RFC IPv6 with port, case-insensitive name",
			value: `For="[2001:db8:cafe::17]:4711"`,
			expected: []map[string]string{
				{"for": "[2001:db8:cafe::17]:4711"},
			},
		},
		{
			desc:  "RFC multiple pairs",
			value: `for=192.0.2.60;proto=http;by=203.0.113.43`,
			expected: []map[string]string{{
				"for":   "192.0.2.60",
				"proto": "http",
				"by":    "203.0.113.43",
			}},
		},
		{
			desc:  "RFC multiple elements",
			value: `for=192.0.2.43, for=198.51.100.17`,
			expected: []map[string]string{
				{"for": "192.0.2.43"},
				{"for": "198.51.100.17"},
			},
		},
		{
			desc:  "whitespace around separators",
			value: ` for=192.0.2.43 ; host=example.com ,  for=unknown `,
			expected: []map[string]string{
				{"for": "192.0.2.43", "host": "example.com"},
				{"for": "unknown"},
			},
		},
		{
			desc:  "delimiters and escapes inside quotes",
			value: `for="a;b,c", host="a\"b\\c"`,
			expected: []map[string]string{
				{"for": "a;b,c"},
				{"host": `a"b\c`},
			},
		},
		{
			desc:  "extension parameters",
			value: `for=1.2.3.4;Secret=abc`,
			expected: []map[string]string{{
				"for":    "1.2.3.4",
				"secret": "abc",
			}},
		},
		{
			desc:  "empty elements and pairs",
			value: `,for=1.2.3.4;;,`,
			expected: []map[string]string{{
				"for": "1.2.3.4",
			}},
		},
		{
			desc:  "empty quoted value",
			value: `for=""`,
			expected: []map[string]string{{
				"for": "",
			}},
		},
		{
			desc:  "escaped backslash at end of quoted string",
			value: `host="a\\"`,
			expected: []map[string]string{{
				"host": `a\`,
			}},
		},
		{
			desc:  "mixed case names and obfuscated node",
			value: `BY=_hidden;Proto=HTTPS;HOST="example.com:8080"`,
			expected: []map[string]string{
				{"by": "_hidden", "proto": "HTTPS", "host": "example.com:8080"},
			},
		},
		{desc: "empty", value: ""},
		{desc: "blank", value: "  "},
		{
			desc:    "only separators",
			value:   " , ",
			wantErr: "no Forwarded element found",
		},
		{
			desc:    "duplicate parameter",
			value:   `for=1.2.3.4;FOR=5.6.7.8`,
			wantErr: `duplicate parameter "for"`,
		},
		{
			desc:    "missing equal",
			value:   `for`,
			wantErr: "missing '='",
		},
		{
			desc:    "unterminated quote",
			value:   `for="abc`,
			wantErr: "unterminated quoted-string",
		},
		{
			desc:    "unterminated escape",
			value:   `for="abc\"`,
			wantErr: "unterminated quoted-string",
		},
		{
			desc:    "invalid token value",
			value:   `for=[::1]`,
			wantErr: `invalid token "[::1]"`,
		},
		{
			desc:    "invalid token name",
			value:   `f or=abc`,
			wantErr: `invalid parameter name "f or"`,
		},
		{
			desc:    "empty value",
			value:   `for=`,
			wantErr: `invalid token ""`,
		},
		{
			desc:    "extra token after quoted string",
			value:   `for="a"b`,
			wantErr: "unterminated quoted-string",
		},
		{
			desc:    "quote inside token",
			value:   `for=a"b"`,
			wantErr: "invalid token",
		},
		{
			desc:    "equal sign inside token",
			value:   `for=a=b`,
			wantErr: `invalid token "a=b"`,
		},
		{
			desc:    "empty name",
			value:   `=abc`,
			wantErr: `invalid parameter name ""`,
		},
		{
			desc:    "unterminated quote after valid element",
			value:   `for=1.2.3.4, for="abc`,
			wantErr: "unterminated quoted-string",
		},
		{
			desc:    "error in second element",
			value:   `for=1.2.3.4, for`,
			wantErr: "missing '='",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			elements, err := parseForwardedHeader(test.value)
			if test.wantErr != "" {
				require.ErrorContains(t, err, test.wantErr)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expected, elements)
		})
	}
}

func Test_isTChar(t *testing.T) {
	expected := "!#$%&'*+-.0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ^_`abcdefghijklmnopqrstuvwxyz|~"

	var got []byte

	for c := range 256 {
		if isTChar(byte(c)) {
			got = append(got, byte(c))
		}
	}

	t.Logf("tchar: %s", got)

	assert.Equal(t, expected, string(got))
}
