package servermock

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
)

const (
	authorizationHeader = "Authorization"
	contentTypeHeader   = "Content-Type"
	acceptHeader        = "Accept"
)

const (
	applicationJSONMimeType = "application/json"
	applicationXMLMimeType  = "application/xml"
	applicationFormMimeType = "application/x-www-form-urlencoded"
)

// ClientBuilder defines a function type for creating a client of type T based on a httptest.Server instance.
type ClientBuilder[T any] func(server *httptest.Server) (T, error)

// Builder is a type that facilitates the construction of testable HTTP clients and server.
// It allows defining routes, attaching middleware, and creating custom HTTP clients.
type Builder[T any] struct {
	mux   *http.ServeMux
	chain []Link

	clientBuilder ClientBuilder[T]
}

func NewBuilder[T any](clientBuilder ClientBuilder[T], chain ...Link) *Builder[T] {
	return &Builder[T]{
		mux:           http.NewServeMux(),
		chain:         chain,
		clientBuilder: clientBuilder,
	}
}

func (b *Builder[T]) Route(pattern string, handler http.Handler, chain ...Link) *Builder[T] {
	if handler == nil {
		handler = Noop()
	}

	for _, link := range slices.Backward(b.chain) {
		handler = link.Bind(handler)
	}

	for _, link := range slices.Backward(chain) {
		handler = link.Bind(handler)
	}

	b.mux.Handle(pattern, handler)

	return b
}

func (b *Builder[T]) Build(t *testing.T) T {
	t.Helper()

	server := httptest.NewServer(b.mux)
	t.Cleanup(server.Close)

	client, err := b.clientBuilder(server)
	require.NoError(t, err)

	return client
}

func (b *Builder[T]) BuildHTTPS(t *testing.T) T {
	t.Helper()

	server := httptest.NewTLSServer(b.mux)
	t.Cleanup(server.Close)

	client, err := b.clientBuilder(server)
	require.NoError(t, err)

	return client
}

func cmpJSON(expectedRaw, actualRaw []byte, expected, actual any) error {
	err := json.Unmarshal(expectedRaw, &expected)
	if err != nil {
		return fmt.Errorf("the expected content is not valid JSON: %w", err)
	}

	err = json.Unmarshal(actualRaw, &actual)
	if err != nil {
		return fmt.Errorf("the content is not valid JSON: %w", err)
	}

	if !cmp.Equal(actual, expected) {
		return fmt.Errorf("content differences:\n%s", cmp.Diff(actual, expected))
	}

	return nil
}
