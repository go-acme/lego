package internal

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const fakeToken = "hdlhcdkd0bid6c29fhfu1s7123.202357ec-d5ca-4a0a-846c-2dabe0266ef4"

func mockBuilder() *servermock.Builder[*Client] {
	return servermock.NewBuilder[*Client](
		func(server *httptest.Server) (*Client, error) {
			client, err := NewClient("user", "secret", "")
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

func TestClient_GetRecords(t *testing.T) {
	client := mockBuilder().
		Route("POST /domains/dns",
			servermock.ResponseFromFixture("info.json"),
			servermock.CheckHeader().
				WithAuthorization("Bearer "+fakeToken),
			servermock.CheckRequestJSONBodyFromFixture("info-request.json"),
		).
		Build(t)

	records, err := client.GetRecords(mockAuthContext(t), "example.com")
	require.NoError(t, err)

	expected := []Record{
		{Index: "0", Value: "10.18.5.59", Type: "A", Category: "zoneMain"},
		{Index: "2", Name: "autoconfig", Value: "autoconfig.spaceweb.ru.", Type: "CNAME", Category: "subdom"},
		{Index: "0", Value: "mx1.spaceweb.ru.", Type: "MX", Category: "mx"},
		{Index: "0", Domain: "@", Value: "v=spf1 include:_spf.spaceweb.ru ~all", Type: "TXT", Category: "mainTxt"},
		{Index: "1", Domain: "_acme-challenge", Value: "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY", Type: "TXT", Category: "txt"},
	}

	assert.Equal(t, expected, records)
}

func TestClient_GetRecords_error(t *testing.T) {
	client := mockBuilder().
		Route("POST /domains/dns",
			servermock.ResponseFromFixture("error.json"),
		).
		Build(t)

	_, err := client.GetRecords(mockAuthContext(t), "example.com")
	require.EqualError(t, err, "-32601: Object not found")
}

func TestClient_EditTXT_add(t *testing.T) {
	client := mockBuilder().
		Route("POST /domains/dns",
			servermock.ResponseFromFixture("editTxt.json"),
			servermock.CheckHeader().
				WithAuthorization("Bearer "+fakeToken),
			servermock.CheckRequestJSONBodyFromFixture("editTxt-add-request.json"),
		).
		Build(t)

	params := EditTxtParams{
		Domain:    "example.com",
		Action:    ActionAdd,
		SubDomain: "_acme-challenge",
		Value:     "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
	}

	err := client.EditTXT(mockAuthContext(t), params)
	require.NoError(t, err)
}

func TestClient_EditTXT_delete(t *testing.T) {
	client := mockBuilder().
		Route("POST /domains/dns",
			servermock.ResponseFromFixture("editTxt.json"),
			servermock.CheckHeader().
				WithAuthorization("Bearer "+fakeToken),
			servermock.CheckRequestJSONBodyFromFixture("editTxt-del-request.json"),
		).
		Build(t)

	params := EditTxtParams{
		Domain:    "example.com",
		Action:    ActionDelete,
		Index:     "1",
		SubDomain: "_acme-challenge",
		Value:     "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
	}

	err := client.EditTXT(mockAuthContext(t), params)
	require.NoError(t, err)
}

func TestClient_EditTXT_error(t *testing.T) {
	client := mockBuilder().
		Route("POST /domains/dns",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(http.StatusInternalServerError),
		).
		Build(t)

	params := EditTxtParams{
		Domain:    "example.com",
		Action:    ActionAdd,
		SubDomain: "_acme-challenge",
		Value:     "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY",
	}

	err := client.EditTXT(mockAuthContext(t), params)
	require.EqualError(t, err, "-32601: Object not found")
}
