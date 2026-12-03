package internal

import (
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mockBuilder() *servermock.Builder[*Client] {
	return servermock.NewBuilder[*Client](
		func(server *httptest.Server) (*Client, error) {
			client := NewClient(server.Client())
			client.BaseURL, _ = url.Parse(server.URL)

			return client, nil
		},
		servermock.CheckHeader().
			WithJSONHeaders(),
	)
}

func TestClient_GetPublicZonesPage(t *testing.T) {
	client := mockBuilder().
		Route("GET /v1/publicZones",
			servermock.ResponseFromFixture("zones.json"),
			servermock.CheckQueryParameter().Strict().
				With("projectId", "xxx"),
		).
		Build(t)

	zones, err := client.GetPublicZones(t.Context(), "xxx", "")
	require.NoError(t, err)

	expected := &PublicZonesResponse{
		Zones: []PublicZone{{
			ID:        "59556fcd-95ff-451f-b49b-9732f21f944a",
			CreateAt:  time.Date(2023, 7, 23, 8, 12, 41, 0, time.UTC),
			UpdatedAt: time.Date(2023, 7, 24, 5, 50, 28, 0, time.UTC),
			ProjectID: "2d7b6194-2b83-4f71-86fd-a1e727e347b2",
			Name:      "example",
			Domain:    "example.com.",
			State:     "ok",
		}},
	}

	assert.Equal(t, expected, zones)
}

func TestClient_GetPublicZones_error(t *testing.T) {
	client := mockBuilder().
		Route("GET /v1/publicZones",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(401),
		).
		Build(t)

	_, err := client.GetPublicZones(t.Context(), "xxx", "")
	require.EqualError(t, err, "7: permission denied")
}

func TestClient_CreatePublicRecord(t *testing.T) {
	client := mockBuilder().
		Route("POST /v1/publicRecordsSole",
			servermock.ResponseFromFixture("operation.json"),
			servermock.CheckRequestJSONBodyFromFixture("record-request.json"),
		).
		Build(t)

	record := PublicRecord{
		PublicZoneID: "59556fcd-95ff-451f-b49b-9732f21f944a",
		Name:         "_acme-challenge",
		Type:         "txt",
		Values:       []string{"ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY"},
		TTL:          120,
	}

	op, err := client.CreatePublicRecord(t.Context(), record)
	require.NoError(t, err)

	expected := &Operation{
		ID:          "7f2c1d0e-3a4b-4c5d-8e9f-0a1b2c3d4e5f",
		ResourceID:  "9b8a7c6d-5e4f-4a3b-2c1d-0e9f8a7b6c5d",
		CreatedAt:   time.Date(2023, 7, 24, 5, 50, 28, 0, time.UTC),
		UpdatedAt:   time.Date(2023, 7, 24, 5, 50, 29, 0, time.UTC),
		Done:        true,
		Description: "Create record",
	}

	assert.Equal(t, expected, op)
}

func TestClient_CreatePublicRecord_error(t *testing.T) {
	client := mockBuilder().
		Route("POST /v1/publicRecordsSole",
			servermock.ResponseFromFixture("operation-error.json").
				WithStatusCode(400),
		).
		Build(t)

	_, err := client.CreatePublicRecord(t.Context(), PublicRecord{})
	require.EqualError(t, err, "3: invalid argument")
}

func TestClient_DeletePublicRecord(t *testing.T) {
	client := mockBuilder().
		Route("DELETE /v1/publicRecordsSole/rrr",
			servermock.ResponseFromFixture("operation.json"),
		).
		Build(t)

	op, err := client.DeletePublicRecord(t.Context(), "rrr")
	require.NoError(t, err)

	assert.Equal(t, "7f2c1d0e-3a4b-4c5d-8e9f-0a1b2c3d4e5f", op.ID)
}

func TestClient_GetOperation(t *testing.T) {
	client := mockBuilder().
		Route("GET /v1/operations/ooo",
			servermock.ResponseFromFixture("operation.json"),
		).
		Build(t)

	op, err := client.GetOperation(t.Context(), "ooo")
	require.NoError(t, err)

	assert.True(t, op.Done)
	assert.Equal(t, "9b8a7c6d-5e4f-4a3b-2c1d-0e9f8a7b6c5d", op.ResourceID)
}
