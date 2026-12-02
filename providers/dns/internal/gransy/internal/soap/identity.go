package soap

import (
	"context"
	"errors"
)

type token string

const ssidKey token = "ssid"

// Login authenticates the client and stores the session ID for the next commands.
// https://subreg.cz/manual/?cmd=Login
func (c *Client) Login(ctx context.Context) (*LoginData, error) {
	cmd := Login{NS: c.typesNS, Login: c.login, Password: c.password}

	data, err := call[LoginData](ctx, c, "Login", cmd)
	if err != nil {
		return nil, err
	}

	if data == nil || data.SSID == "" {
		return nil, errors.New("no session ID provided by the server")
	}

	return data, nil
}

func (c *Client) CreateAuthenticatedContext(ctx context.Context) (context.Context, error) {
	tok, err := c.Login(ctx)
	if err != nil {
		return nil, err
	}

	return context.WithValue(ctx, ssidKey, tok.SSID), nil
}

func getSSID(ctx context.Context) string {
	tok, ok := ctx.Value(ssidKey).(string)
	if !ok {
		return ""
	}

	return tok
}
