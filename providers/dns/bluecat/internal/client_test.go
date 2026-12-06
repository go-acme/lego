package internal

import (
	"net/http/httptest"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mockBuilder() *servermock.Builder[*Client] {
	return servermock.NewBuilder(
		func(server *httptest.Server) (*Client, error) {
			client := NewClient(server.URL, "user", "secret")
			client.HTTPClient = server.Client()

			return client, nil
		})
}

func TestClient_LookupParentZoneID(t *testing.T) {
	client := mockBuilder().
		Route("GET /Services/REST/v1/getEntityByName",
			servermock.SubRoutesQuery("name").
				Route("com",
					servermock.JSONEncode(EntityResponse{
						ID:         2,
						Name:       "com",
						Type:       ZoneType,
						Properties: "test",
					}),
				).
				WithFallback(servermock.RawStringResponse(`{}`)),
		).
		Build(t)

	parentID, name, err := client.LookupParentZoneID(t.Context(), 2, "foo.example.com")
	require.NoError(t, err)

	assert.EqualValues(t, 2, parentID)
	assert.Equal(t, "foo.example", name)
}
