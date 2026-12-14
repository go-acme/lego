package servermock

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
)

// RequestBodyJSONLink validates JSON request bodies.
type RequestBodyJSONLink struct {
	body     []byte
	filename string
	data     any
}

// CheckRequestJSONBody creates a [RequestBodyJSONLink] initialized with a string.
func CheckRequestJSONBody(body string) *RequestBodyJSONLink {
	return &RequestBodyJSONLink{body: []byte(body)}
}

// CheckRequestJSONBodyFromStruct creates a [RequestBodyJSONLink] initialized with a struct.
func CheckRequestJSONBodyFromStruct(data any) *RequestBodyJSONLink {
	return &RequestBodyJSONLink{data: data}
}

// CheckRequestJSONBodyFromFile creates a [RequestBodyJSONLink] initialized with the provided request body file.
func CheckRequestJSONBodyFromFile(filename string) *RequestBodyJSONLink {
	return &RequestBodyJSONLink{
		filename: filename,
	}
}

// CheckRequestJSONBodyFromFixture creates a [RequestBodyJSONLink] initialized with the provided request body file from the `fixtures` directory.
func CheckRequestJSONBodyFromFixture(filename string) *RequestBodyJSONLink {
	return CheckRequestJSONBodyFromFile(filepath.Join("fixtures", filename))
}

// CheckRequestJSONBodyFromInternal creates a [RequestBodyJSONLink] initialized with the provided request body file from the `internal/fixtures` directory.
func CheckRequestJSONBodyFromInternal(filename string) *RequestBodyJSONLink {
	return CheckRequestJSONBodyFromFile(filepath.Join("internal", "fixtures", filename))
}

func (l *RequestBodyJSONLink) Bind(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		if req.ContentLength == 0 {
			http.Error(rw, fmt.Sprintf("%s: empty request body", req.URL.Path), http.StatusBadRequest)
			return
		}

		req.Body = io.NopCloser(req.Body)

		body, err := io.ReadAll(req.Body)
		if err != nil {
			http.Error(rw, err.Error(), http.StatusInternalServerError)
			return
		}

		_ = req.Body.Close()

		var expected, actual any

		expectedRaw := slices.Clone(l.body)

		switch {
		case l.filename != "":
			expectedRaw, err = os.ReadFile(l.filename)
			if err != nil {
				http.Error(rw, err.Error(), http.StatusInternalServerError)
				return
			}

		case l.data != nil:
			expectedRaw, err = json.Marshal(l.data)
			if err != nil {
				http.Error(rw, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		if len(expectedRaw) == 0 {
			http.Error(rw, fmt.Sprintf("%s: empty expected request body", req.URL.Path), http.StatusBadRequest)
			return
		}

		err = cmpJSON(expectedRaw, body, expected, actual)
		if err != nil {
			http.Error(rw, fmt.Sprintf("%s: request body: %v", req.URL.Path, err), http.StatusBadRequest)
			return
		}

		next.ServeHTTP(rw, req)
	})
}
