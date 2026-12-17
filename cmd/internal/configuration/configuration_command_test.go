package configuration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func TestCommand_UnmarshalYAML(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		expected *Command
	}{
		{
			desc:     "string is split",
			input:    "command: echo foo bar",
			expected: &Command{Run: "echo", Arguments: []string{"foo", "bar"}, legacy: true},
		},
		{
			desc:     "object without arguments",
			input:    "command:\n  run: '/opt/my dir/hook.sh'",
			expected: &Command{Run: "/opt/my dir/hook.sh"},
		},
		{
			desc:     "object with arguments",
			input:    "command:\n  run: echo\n  arguments: ['argument 1', 'arg2']",
			expected: &Command{Run: "echo", Arguments: []string{"argument 1", "arg2"}},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			var h Hook

			err := yaml.Unmarshal([]byte(test.input), &h)
			require.NoError(t, err)

			assert.Equal(t, test.expected, h.Cmd)
		})
	}
}

func TestCommand_UnmarshalYAML_error(t *testing.T) {
	var h Hook

	err := yaml.Unmarshal([]byte("command: [echo, foo]"), &h)

	require.EqualError(t, err, "line 1: command must be a string or an object")
}
