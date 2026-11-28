package internal

import (
	"net/http"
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
			client, err := NewClient("secret")
			if err != nil {
				return nil, err
			}

			client.BaseURL, _ = url.Parse(server.URL)
			client.HTTPClient = server.Client()

			return client, nil
		},
		servermock.CheckHeader().
			WithJSONHeaders().
			WithAuthorization("Bearer secret"),
	)
}

func TestClient_CreateRecord(t *testing.T) {
	client := mockBuilder().
		Route("POST /dns/example.com",
			servermock.ResponseFromFixture("create_record.json"),
			servermock.CheckRequestJSONBodyFromFixture("create_record-request.json"),
		).
		Build(t)

	request := CreateRecordRequest{
		Records: []DNSRecordInput{{
			Name: "_acme-challenge",
			Type: "TXT",
			Fields: Fields{
				Content: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
			},
		}},
	}

	result, err := client.CreateRecord(t.Context(), "example.com", request)
	require.NoError(t, err)

	expected := &APIResponse{
		Status:      "scheduled",
		TaskID:      "928144",
		CreatedAt:   time.Date(2026, time.September, 28, 10, 15, 24, 0, time.UTC),
		CompletedAt: time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
	}

	assert.Equal(t, expected, result)
}

func TestClient_CreateRecord_error_400(t *testing.T) {
	client := mockBuilder().
		Route("POST /dns/example.com",
			servermock.ResponseFromFixture("error_400.json").
				WithStatusCode(http.StatusBadRequest),
		).
		Build(t)

	request := CreateRecordRequest{}

	_, err := client.CreateRecord(t.Context(), "example.com", request)
	require.EqualError(t, err, "invalid_parameter: Invalid request parameters.; invalid_format: records[0].fields.ip: Must be a valid IP address. (correlationId: 550e8400-e29b-41d4-a716-446655440000)")
}

func TestClient_CreateRecord_error_403(t *testing.T) {
	client := mockBuilder().
		Route("POST /dns/example.com",
			servermock.ResponseFromFixture("error_403.json").
				WithStatusCode(http.StatusBadRequest),
		).
		Build(t)

	request := CreateRecordRequest{}

	_, err := client.CreateRecord(t.Context(), "example.com", request)
	require.EqualError(t, err, "forbidden: You do not have permission to perform this operation.; required permissions: dns:write (correlationId: 550e8400-e29b-41d4-a716-446655440000)")
}

func TestClient_DeleteRecord(t *testing.T) {
	client := mockBuilder().
		Route("DELETE /dns/example.com",
			servermock.ResponseFromFixture("delete_record.json"),
			servermock.CheckRequestJSONBodyFromFixture("delete_record-request.json"),
		).
		Build(t)

	request := DeleteRecordRequest{
		Record: DNSRecordCriteria{
			Name:  "_acme-challenge",
			Type:  "TXT",
			Value: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
		},
	}

	result, err := client.DeleteRecord(t.Context(), "example.com", request)
	require.NoError(t, err)

	expected := &APIResponse{
		Status:      "scheduled",
		TaskID:      "928145",
		CreatedAt:   time.Date(2026, time.September, 28, 10, 15, 24, 0, time.UTC),
		CompletedAt: time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
	}

	assert.Equal(t, expected, result)
}

func TestClient_GetTaskStatus(t *testing.T) {
	client := mockBuilder().
		Route("GET /tasks/928144",
			servermock.ResponseFromFixture("task_status_scheduled.json"),
		).
		Build(t)

	result, err := client.GetTaskStatus(t.Context(), "928144")
	require.NoError(t, err)

	expected := &APIResponse{
		Status:      "scheduled",
		TaskID:      "928144",
		CreatedAt:   time.Date(2026, time.September, 28, 10, 15, 24, 0, time.UTC),
		CompletedAt: time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
	}

	assert.Equal(t, expected, result)
}
