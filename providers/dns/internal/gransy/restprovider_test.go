package gransy

import (
	"net/http/httptest"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mockBuilderREST() *servermock.Builder[*RESTProvider] {
	return servermock.NewBuilder(
		func(server *httptest.Server) (*RESTProvider, error) {
			p, err := newRESTProviderConfig(&Config{
				Token:      "secret",
				TTL:        120,
				HTTPClient: server.Client(),
			}, server.URL)
			if err != nil {
				return nil, err
			}

			return p, nil
		},
		servermock.CheckHeader().
			WithAccept("application/json").
			WithAuthorization("Bearer secret"),
	)
}

func TestRESTProvider_Present(t *testing.T) {
	provider := mockBuilderREST().
		Route("POST /dns/example.com/record",
			servermock.ResponseFromFixture("rest_create_record.json"),
			servermock.CheckRequestJSONBodyFromFixture("rest_create_record-request.json"),
		).
		Build(t)

	err := provider.Present(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)

	assert.Equal(t, map[string]string{"abc": "173"}, provider.recordIDs)
}

func TestRESTProvider_CleanUp(t *testing.T) {
	provider := mockBuilderREST().
		Route("DELETE /dns/example.com/record/173",
			servermock.ResponseFromFixture("rest_delete_record.json"),
		).
		Build(t)

	provider.recordIDs["abc"] = "173"

	err := provider.CleanUp(t.Context(), "example.com", "abc", "123d==")
	require.NoError(t, err)

	assert.Empty(t, provider.recordIDs)
}
