package internal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mockBuilder() *servermock.Builder[*Client] {
	return servermock.NewBuilder[*Client](
		func(server *httptest.Server) (*Client, error) {
			client, err := NewClient("user", "secret")
			if err != nil {
				return nil, err
			}

			client.BaseURL, _ = url.Parse(server.URL)
			client.HTTPClient = server.Client()

			return client, nil
		},
		servermock.CheckHeader().
			WithJSONHeaders(),
	)
}

func mockContext(t *testing.T) context.Context {
	t.Helper()

	return context.WithValue(t.Context(), tokenKey, "secret-token")
}

func TestClient_GetRecords(t *testing.T) {
	client := mockBuilder().
		Route("GET /tapi/domain/example.com",
			servermock.ResponseFromFixture("records.json"),
			servermock.CheckHeader().
				With(tokenHeader, "secret-token"),
		).
		Build(t)

	records, err := client.GetRecords(mockContext(t), "example.com")
	require.NoError(t, err)

	expected := []Record{
		{Hash: "0123456789abcdefghijklmnopqrstuvwxyz", Type: "A", Host: "www", TTL: 3600},
		{Hash: "zyxwvutsrqponmlkjihgfedcba9876543210", Type: "TXT", Host: "_acme-challenge", Text: "other-value", TTL: 300},
		{Hash: "abcdefghijklmnopqrstuvwxyz0123456789", Type: "TXT", Host: "_acme-challenge", Text: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY", TTL: 300},
	}

	assert.Equal(t, expected, records)
}

func TestClient_GetRecords_error(t *testing.T) {
	client := mockBuilder().
		Route("GET /tapi/domain/example.com",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(http.StatusInternalServerError),
		).
		Build(t)

	_, err := client.GetRecords(mockContext(t), "example.com")
	require.EqualError(t, err, "500: NOT_LOGGED_IN")
}

func TestClient_CreateRecord(t *testing.T) {
	client := mockBuilder().
		Route("PUT /tapi/domain/example.com",
			servermock.ResponseFromFixture("create_record.json"),
			servermock.CheckRequestJSONBodyFromFixture("create_record-request.json"),
			servermock.CheckHeader().
				With(tokenHeader, "secret-token"),
		).
		Build(t)

	record := Record{
		Type: "TXT",
		Host: "_acme-challenge",
		Text: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
		TTL:  300,
	}

	hash, err := client.CreateRecord(mockContext(t), "example.com", record)
	require.NoError(t, err)

	assert.Equal(t, "abcdefghijklmnopqrstuvwxyz0123456789", hash)
}

func TestClient_CreateRecord_error(t *testing.T) {
	client := mockBuilder().
		Route("PUT /tapi/domain/example.com",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(http.StatusInternalServerError),
		).
		Build(t)

	record := Record{
		Type: "TXT",
		Host: "_acme-challenge",
		Text: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
		TTL:  300,
	}

	_, err := client.CreateRecord(mockContext(t), "example.com", record)
	require.EqualError(t, err, "500: NOT_LOGGED_IN")
}

func TestClient_DeleteRecord(t *testing.T) {
	client := mockBuilder().
		Route("DELETE /tapi/domain/example.com/abcdefghijklmnopqrstuvwxyz0123456789",
			servermock.ResponseFromFixture("delete_record.json"),
			servermock.CheckHeader().
				With(tokenHeader, "secret-token"),
		).
		Build(t)

	err := client.DeleteRecord(mockContext(t), "example.com", "abcdefghijklmnopqrstuvwxyz0123456789")
	require.NoError(t, err)
}

func TestClient_DeleteRecord_error(t *testing.T) {
	client := mockBuilder().
		Route("DELETE /tapi/domain/example.com/abcdefghijklmnopqrstuvwxyz0123456789",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(http.StatusInternalServerError),
		).
		Build(t)

	err := client.DeleteRecord(mockContext(t), "example.com", "abcdefghijklmnopqrstuvwxyz0123456789")
	require.EqualError(t, err, "500: NOT_LOGGED_IN")
}
