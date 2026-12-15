package internal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

const tokenHeader = "MonsterToken"

type token string

const tokenKey token = "token"

// Authenticate gets an authentication token.
func (c *Client) Authenticate(ctx context.Context) (*Token, error) {
	endpoint := c.BaseURL.JoinPath("pub", "account", "authentication")

	req, err := newJSONRequest(ctx, http.MethodPost, endpoint, Auth{Username: c.username, Password: c.password})
	if err != nil {
		return nil, err
	}

	var result APIResponse[*Token]

	err = c.do(req, &result)
	if err != nil {
		return nil, err
	}

	if result.Result == nil || result.Result.Token == "" {
		return nil, errors.New("empty token")
	}

	return result.Result, nil
}

// CreateAuthenticatedContext creates a new authenticated context.
func (c *Client) CreateAuthenticatedContext(ctx context.Context) (context.Context, error) {
	tok, err := c.Authenticate(ctx)
	if err != nil {
		return nil, fmt.Errorf("authenticate: %w", err)
	}

	return context.WithValue(ctx, tokenKey, tok.Token), nil
}

func getToken(ctx context.Context) string {
	tok, ok := ctx.Value(tokenKey).(string)
	if !ok {
		return ""
	}

	return tok
}
