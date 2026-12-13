package hheaders

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_GetLink(t *testing.T) {
	testCases := []struct {
		desc     string
		header   http.Header
		relName  string
		expected string
	}{
		{
			desc: "success",
			header: http.Header{
				"Link": []string{`<https://acme-staging-v02.api.letsencrypt.org/next>; rel="next", <https://acme-staging-v02.api.letsencrypt.org/up?query>; rel="up"`},
			},
			relName:  "up",
			expected: "https://acme-staging-v02.api.letsencrypt.org/up?query",
		},
		{
			desc: "success several lines",
			header: http.Header{
				"Link": []string{`<https://acme-staging-v02.api.letsencrypt.org/next>; rel="next"`, `<https://acme-staging-v02.api.letsencrypt.org/up?query>; rel="up"`},
			},
			relName:  "up",
			expected: "https://acme-staging-v02.api.letsencrypt.org/up?query",
		},
		{
			desc:     "no link",
			header:   http.Header{},
			relName:  "up",
			expected: "",
		},
		{
			desc:     "no header",
			relName:  "up",
			expected: "",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			link := GetLink(test.header, test.relName)

			assert.Equal(t, test.expected, link)
		})
	}
}

func Test_GetLinks(t *testing.T) {
	testCases := []struct {
		desc     string
		header   http.Header
		expected map[string][]string
	}{
		{
			desc: "single line",
			header: http.Header{
				"Link": []string{`<https://example.org/next>; rel="next", <https://example.org/up?query>; rel="up"`},
			},
			expected: map[string][]string{
				"next": {"https://example.org/next"},
				"up":   {"https://example.org/up?query"},
			},
		},
		{
			desc: "several lines and repeated relation",
			header: http.Header{
				"Link": []string{
					`<https://example.org/alt1>; rel="alternate"`,
					`<https://example.org/alt2>; title="x"; rel="alternate"`,
					`<https://example.org/up>; rel="up"`,
				},
			},
			expected: map[string][]string{
				"alternate": {"https://example.org/alt1", "https://example.org/alt2"},
				"up":        {"https://example.org/up"},
			},
		},
		{
			desc:     "no link",
			header:   http.Header{},
			expected: map[string][]string{},
		},
		{
			desc:     "no header",
			expected: map[string][]string{},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			links := GetLinks(test.header)

			assert.Equal(t, test.expected, links)
		})
	}
}

func Test_parseRetryAfter(t *testing.T) {
	testCases := []struct {
		desc     string
		value    string
		expected time.Duration
	}{
		{
			desc:     "empty header value",
			value:    "",
			expected: time.Duration(0),
		},
		{
			desc:     "delay-seconds",
			value:    "123",
			expected: 123 * time.Second,
		},
		{
			desc:     "delay-seconds negative",
			value:    "-123",
			expected: time.Duration(0),
		},
		{
			desc:     "HTTP-date",
			value:    time.Now().Add(3 * time.Second).Format(time.RFC1123),
			expected: 3 * time.Second,
		},
		{
			desc:     "HTTP-date negative",
			value:    time.Now().Add(-3 * time.Second).Format(time.RFC1123),
			expected: time.Duration(0),
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			rt, err := parseRetryAfter(test.value)
			require.NoError(t, err)

			// use a delta of 1.2 because the CI on Windows is slow...
			assert.InDelta(t, test.expected.Seconds(), rt.Seconds(), 1.2)
		})
	}
}
