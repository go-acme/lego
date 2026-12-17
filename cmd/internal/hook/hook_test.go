package hook

import (
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func Test_Launch(t *testing.T) {
	err := Launch(t.Context(), "echo", []string{"foo"}, 1*time.Second, map[string]string{})
	require.NoError(t, err)
}

func Test_Launch_errors(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping test on Windows")
	}

	testCases := []struct {
		desc     string
		command  string
		args     []string
		timeout  time.Duration
		expected string
	}{
		{
			desc:     "kill the hook",
			command:  "sleep",
			args:     []string{"5"},
			timeout:  1 * time.Second,
			expected: "hook timed out",
		},
		{
			desc:     "context timeout on Start",
			command:  "echo",
			args:     []string{"foo"},
			timeout:  1 * time.Nanosecond,
			expected: "start command: context deadline exceeded",
		},
		{
			desc:     "multiple short sleeps",
			command:  "./testdata/sleepy.sh",
			timeout:  1 * time.Second,
			expected: "hook timed out",
		},
		{
			desc:     "long sleep",
			command:  "./testdata/sleeping_beauty.sh",
			timeout:  1 * time.Second,
			expected: "hook timed out",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			err := Launch(t.Context(), test.command, test.args, test.timeout, map[string]string{})
			require.EqualError(t, err, test.expected)
		})
	}
}
