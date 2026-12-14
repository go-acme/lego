package servermock

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// ResponseFromFileHandler handles HTTP responses using the content of a file.
type ResponseFromFileHandler struct {
	statusCode int
	headers    http.Header
	filename   string
}

// ResponseFromFile creates a [ResponseFromFileHandler] using a filename.
func ResponseFromFile(filename string) *ResponseFromFileHandler {
	return &ResponseFromFileHandler{
		statusCode: http.StatusOK,
		headers:    http.Header{},
		filename:   filename,
	}
}

// ResponseFromFixture creates a [ResponseFromFileHandler] using a filename from the `fixtures` directory.
func ResponseFromFixture(filename string) *ResponseFromFileHandler {
	return ResponseFromFile(filepath.Join("fixtures", filename))
}

// ResponseFromInternal creates a [ResponseFromFileHandler] using a filename from the `internal/fixtures` directory.
func ResponseFromInternal(filename string) *ResponseFromFileHandler {
	return ResponseFromFile(filepath.Join("internal", "fixtures", filename))
}

func (h *ResponseFromFileHandler) ServeHTTP(rw http.ResponseWriter, _ *http.Request) {
	for k, values := range h.headers {
		for _, v := range values {
			rw.Header().Add(k, v)
		}
	}

	if h.filename == "" {
		rw.WriteHeader(h.statusCode)
		return
	}

	h.setContentType(rw)

	file, err := os.Open(h.filename)
	if err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}

	defer func() { _ = file.Close() }()

	rw.WriteHeader(h.statusCode)

	_, err = io.Copy(rw, file)
	if err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *ResponseFromFileHandler) WithStatusCode(status int) *ResponseFromFileHandler {
	if status >= http.StatusContinue {
		h.statusCode = status
	}

	return h
}

func (h *ResponseFromFileHandler) WithHeader(name, value string, parameters ...string) *ResponseFromFileHandler {
	if value != "" {
		h.headers.Set(name, value)
	}

	for _, v := range parameters {
		h.headers.Add(name, v)
	}

	return h
}

func (h *ResponseFromFileHandler) setContentType(rw http.ResponseWriter) {
	if h.headers.Get(contentTypeHeader) != "" {
		return
	}

	switch filepath.Ext(h.filename) {
	case ".json":
		rw.Header().Set(contentTypeHeader, applicationJSONMimeType)
	case ".xml":
		rw.Header().Set(contentTypeHeader, applicationXMLMimeType)
	default:
		accept := h.headers.Get(acceptHeader)
		if accept != "" {
			rw.Header().Set(contentTypeHeader, accept)
		}
	}
}
