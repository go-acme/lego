package servermock

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"

	"github.com/google/go-cmp/cmp"
)

// FormLink is a type used for validating and processing form data in HTTP requests.
// It supports strict validation, predefined values, and regex-based checks to ensure form compliance.
type FormLink struct {
	values    url.Values
	regexes   map[string]*regexp.Regexp
	filenames map[string]string

	strict       bool
	usePostForm  bool
	useMultipart bool
	statusCode   int
}

func CheckForm() *FormLink {
	return &FormLink{
		values:     url.Values{},
		regexes:    map[string]*regexp.Regexp{},
		filenames:  map[string]string{},
		statusCode: http.StatusBadRequest,
	}
}

func CheckMultipartForm() *FormLink {
	link := CheckForm()
	link.useMultipart = true

	return link
}

func (l *FormLink) Bind(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		err := l.parseFrom(req)
		if err != nil {
			http.Error(rw, err.Error(), l.statusCode)
			return
		}

		form := req.Form
		if l.usePostForm {
			form = req.PostForm
		}

		if l.strict {
			if len(form) != len(l.values)+len(l.regexes)+len(l.filenames) {
				msg := fmt.Sprintf("invalid query parameters, got %v, want %v", req.Form, l.values)
				http.Error(rw, msg, l.statusCode)

				return
			}
		}

		for k, v := range l.values {
			value := form[k]
			if !slices.Equal(v, value) {
				msg := fmt.Sprintf("invalid %q form value, got %q, want %q", k, value, v)
				http.Error(rw, msg, l.statusCode)

				return
			}
		}

		for k, exp := range l.regexes {
			value := form.Get(k)
			if !exp.MatchString(value) {
				msg := fmt.Sprintf("invalid %q form value, %q doesn't match to %q", k, value, exp)
				http.Error(rw, msg, l.statusCode)

				return
			}
		}

		for k, filename := range l.filenames {
			value := form.Get(k)

			var expected, actual any

			expectedRaw, err := os.ReadFile(filename)
			if err != nil {
				http.Error(rw, err.Error(), http.StatusInternalServerError)
				return
			}

			err = json.Unmarshal(expectedRaw, &expected)
			if err != nil {
				msg := fmt.Sprintf("the expected %q form value is not valid JSON: %v", k, err)
				http.Error(rw, msg, http.StatusBadRequest)

				return
			}

			err = json.Unmarshal([]byte(value), &actual)
			if err != nil {
				msg := fmt.Sprintf("%q form value is not valid JSON: %v", k, err)
				http.Error(rw, msg, http.StatusBadRequest)

				return
			}

			if !cmp.Equal(actual, expected) {
				msg := fmt.Sprintf("%q form value differences: %s", k, cmp.Diff(actual, expected))
				http.Error(rw, msg, http.StatusBadRequest)

				return
			}
		}
		next.ServeHTTP(rw, req)
	})
}

func (l *FormLink) Strict() *FormLink {
	l.strict = true

	return l
}

func (l *FormLink) UsePostForm() *FormLink {
	l.usePostForm = true

	return l
}

func (l *FormLink) With(name, value string) *FormLink {
	l.values.Set(name, value)

	return l
}

func (l *FormLink) WithJSONFixture(name, filename string) *FormLink {
	l.filenames[name] = filepath.Join("fixtures", filename)

	return l
}

func (l *FormLink) WithJSONInternal(name, filename string) *FormLink {
	l.filenames[name] = filepath.Join("internal", "fixtures", filename)

	return l
}

func (l *FormLink) WithRegexp(name, exp string) *FormLink {
	l.regexes[name] = regexp.MustCompile(exp)

	return l
}

func (l *FormLink) parseFrom(req *http.Request) error {
	if l.useMultipart {
		return req.ParseMultipartForm(32 << 20)
	}

	return req.ParseForm()
}
