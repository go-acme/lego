package internal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"time"

	"github.com/pquerna/otp/totp"
)

type token string

const tokenKey token = "token"

// GetToken gets an authentication token.
// - https://apidoc.sweb.ru/instructions#getting_token_api
func (c *Client) GetToken(ctx context.Context) (string, error) {
	// The cookies returned by getToken must be sent to getToken2fa.
	jar, err := cookiejar.New(nil)
	if err != nil {
		return "", fmt.Errorf("create cookie jar: %w", err)
	}

	authClient := *c.HTTPClient
	authClient.Jar = jar

	getTokenRequest := newAPIRequest("getToken", Credentials{Login: c.login, Password: c.password})

	tok, err := c.getToken(ctx, &authClient, getTokenRequest)
	if err == nil {
		return tok, nil
	}

	apiErr, ok := errors.AsType[*APIError](err)
	if !ok || apiErr.Code != errCode2FARequired || c.totpSecret == "" {
		return "", err
	}

	code, err := totp.GenerateCode(c.totpSecret, time.Now())
	if err != nil {
		return "", fmt.Errorf("generate TOTP: %w", err)
	}

	getToken2faRequest := newAPIRequest("getToken2fa", TwoFACode{Code: code})

	tok, err = c.getToken(ctx, &authClient, getToken2faRequest)
	if err != nil {
		return "", fmt.Errorf("2FA: %w", err)
	}

	return tok, nil
}

func (c *Client) CreateAuthenticatedContext(ctx context.Context) (context.Context, error) {
	tok, err := c.GetToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("get token: %w", err)
	}

	return context.WithValue(ctx, tokenKey, tok), nil
}

func (c *Client) getToken(ctx context.Context, client *http.Client, payload APIRequest) (string, error) {
	req, err := newJSONRequest(ctx, http.MethodPost, c.BaseURL.JoinPath("notAuthorized/"), payload)
	if err != nil {
		return "", err
	}

	var tok string

	err = do(client, req, &tok)
	if err != nil {
		return "", err
	}

	if tok == "" {
		return "", errors.New("empty token")
	}

	return tok, nil
}

func getToken(ctx context.Context) string {
	tok, ok := ctx.Value(tokenKey).(string)
	if !ok {
		return ""
	}

	return tok
}
