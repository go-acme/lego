package internal

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mockAuthContext(t *testing.T) context.Context {
	t.Helper()

	return context.WithValue(t.Context(), tokenKey, fakeToken)
}

func extractRPCRequest(req *http.Request) (*APIRequest, error) {
	raw, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}

	req.Body = io.NopCloser(bytes.NewReader(raw))

	rpcReq := &APIRequest{}

	err = json.Unmarshal(raw, rpcReq)
	if err != nil {
		return nil, err
	}

	return rpcReq, nil
}

// matchRPCMethod matches the JSON-RPC method from the request body.
func matchRPCMethod(method string) servermock.RouteMatcher[*APIRequest] {
	return func(req *APIRequest) bool {
		return req.Method == method
	}
}

func TestClient_GetToken(t *testing.T) {
	client := mockBuilder().
		Route("POST /notAuthorized/",
			servermock.ResponseFromFixture("getToken.json"),
			servermock.CheckRequestJSONBodyFromFixture("getToken-request.json"),
		).
		Build(t)

	tok, err := client.GetToken(t.Context())
	require.NoError(t, err)

	assert.Equal(t, fakeToken, tok)
}

func TestClient_GetToken_error(t *testing.T) {
	client := mockBuilder().
		Route("POST /notAuthorized/",
			servermock.ResponseFromFixture("getToken-2fa_required.json"),
		).
		Build(t)

	_, err := client.GetToken(t.Context())
	require.EqualError(t, err, "-32401: Необходимо ввести код двухфакторной аутентификации")
}

func TestClient_GetToken_2fa(t *testing.T) {
	client := servermock.NewBuilder[*Client](
		func(server *httptest.Server) (*Client, error) {
			client, err := NewClient("user", "secret", "JBSWY3DPEHPK3PXP")
			if err != nil {
				return nil, err
			}

			client.BaseURL, _ = url.Parse(server.URL)
			client.HTTPClient = server.Client()

			return client, nil
		},
		servermock.CheckHeader().
			WithJSONHeaders(),
	).
		Route("POST /notAuthorized/",
			servermock.SubRoutes(extractRPCRequest).
				Route(matchRPCMethod("getToken"),
					servermock.ResponseFromFixture("getToken-2fa_required.json").
						WithHeader("Set-Cookie", "PHPSESSID=abc123; Path=/"),
					servermock.CheckRequestJSONBodyFromFixture("getToken-request.json"),
				).
				Route(matchRPCMethod("getToken2fa"),
					servermock.ResponseFromFixture("getToken2fa.json"),
					servermock.CheckHeader().
						With("Cookie", "PHPSESSID=abc123"),
				),
		).
		Build(t)

	tok, err := client.GetToken(t.Context())
	require.NoError(t, err)

	assert.Equal(t, "q7m2xk9v4c1n8p6r0t5b3j2s1a.8f4b2c71-9d63-4e2a-b58f-1c7d3a90e6b4", tok)
}

func TestClient_CreateAuthenticatedContext(t *testing.T) {
	client := mockBuilder().
		Route("POST /notAuthorized/",
			servermock.ResponseFromFixture("getToken.json"),
			servermock.CheckRequestJSONBodyFromFixture("getToken-request.json"),
		).
		Build(t)

	ctx, err := client.CreateAuthenticatedContext(t.Context())
	require.NoError(t, err)

	assert.Equal(t, fakeToken, getToken(ctx))
}

func TestClient_CreateAuthenticatedContext_error(t *testing.T) {
	client := mockBuilder().
		Route("POST /notAuthorized/",
			servermock.ResponseFromFixture("error.json").
				WithStatusCode(http.StatusUnauthorized),
		).
		Build(t)

	_, err := client.CreateAuthenticatedContext(t.Context())
	require.EqualError(t, err, "get token: -32601: Object not found")
}
