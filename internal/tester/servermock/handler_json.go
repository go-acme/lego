package servermock

import (
	"encoding/json"
	"net/http"
)

// JSONEncodeHandler is a handler that encodes data into JSON and writes it to an HTTP response.
type JSONEncodeHandler struct {
	data       any
	headers    http.Header
	statusCode int
}

func JSONEncode(data any) *JSONEncodeHandler {
	return &JSONEncodeHandler{
		data:       data,
		statusCode: http.StatusOK,
		headers:    http.Header{contentTypeHeader: []string{applicationJSONMimeType}},
	}
}

func (h *JSONEncodeHandler) ServeHTTP(rw http.ResponseWriter, _ *http.Request) {
	for k, values := range h.headers {
		for _, v := range values {
			rw.Header().Add(k, v)
		}
	}

	rw.WriteHeader(h.statusCode)

	err := json.NewEncoder(rw).Encode(h.data)
	if err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *JSONEncodeHandler) WithStatusCode(status int) *JSONEncodeHandler {
	if status >= http.StatusContinue {
		h.statusCode = status
	}

	return h
}

func (h *JSONEncodeHandler) WithHeader(name, value string, parameters ...string) *JSONEncodeHandler {
	if value != "" {
		h.headers.Set(name, value)
	}

	for _, v := range parameters {
		h.headers.Add(name, v)
	}

	return h
}
