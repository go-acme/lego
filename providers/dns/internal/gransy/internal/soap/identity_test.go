package soap

import (
	"context"
	"net/http"
	"testing"

	"github.com/go-acme/lego/v5/internal/tester/servermock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const fakeSSID = "sid123"

func mockContext(t *testing.T) context.Context {
	t.Helper()

	return context.WithValue(t.Context(), ssidKey, fakeSSID)
}

func TestClient_Login(t *testing.T) {
	client := mockBuilder().
		Route("POST /soap/cmd.php",
			servermock.ResponseFromFixture("login.xml"),
			servermock.CheckHeader().
				With("SOAPAction", `"http://subreg.cz/wsdl#Login"`),
			servermock.CheckQueryParameter().Strict().With("soap_format", "1"),
			servermock.CheckRequestBodyFromFixture("login-request.xml").IgnoreWhitespace(),
		).
		Build(t)

	token, err := client.Login(t.Context())
	require.NoError(t, err)

	expected := &LoginData{SSID: fakeSSID}

	assert.Equal(t, expected, token)
}

func TestClient_Login_error(t *testing.T) {
	client := mockBuilder().
		Route("POST /soap/cmd.php",
			servermock.ResponseFromFixture("error.xml"),
		).
		Build(t)

	_, err := client.Login(t.Context())
	require.EqualError(t, err, "major: 500, minor: 101, message: Invalid login or password")
}

func TestClient_Login_fault(t *testing.T) {
	client := mockBuilder().
		Route("POST /soap/cmd.php",
			servermock.ResponseFromFixture("fault.xml").
				WithStatusCode(http.StatusInternalServerError),
		).
		Build(t)

	_, err := client.Login(t.Context())
	require.EqualError(t, err, "SOAP fault: SOAP-ENV:Server: Internal error")
}

func TestClient_Login_noSession(t *testing.T) {
	client := mockBuilder().
		Route("POST /soap/cmd.php",
			servermock.ResponseFromFixture("add_dns_record.xml"),
		).
		Build(t)

	_, err := client.Login(t.Context())
	require.EqualError(t, err, "no session ID provided by the server")
}

func TestClient_Login_invalidXML(t *testing.T) {
	client := mockBuilder().
		Route("POST /soap/cmd.php",
			servermock.RawStringResponse("not XML").WithStatusCode(http.StatusBadGateway),
		).
		Build(t)

	_, err := client.Login(t.Context())
	require.EqualError(t, err, "unexpected status code: [status code: 502] body: not XML")
}
