package internal

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/oauth2"
)

const defaultAuthBaseURL = "https://iam.api.cloud.ru/api/v1"

//nolint:containedctx // Because of the interface oauth2.TokenSource.
type TokenSource struct {
	BaseURL    *url.URL
	HTTPClient *http.Client

	ctx    context.Context
	keyID  string
	secret string
}

func NewTokenSource(ctx context.Context, keyID, secret string) (*TokenSource, error) {
	if keyID == "" || secret == "" {
		return nil, errors.New("credentials missing")
	}

	baseURL, _ := url.Parse(defaultAuthBaseURL)

	return &TokenSource{
		BaseURL:    baseURL,
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
		ctx:        ctx,
		keyID:      keyID,
		secret:     secret,
	}, nil
}

func (s *TokenSource) Token() (*oauth2.Token, error) {
	endpoint := s.BaseURL.JoinPath("auth", "token")

	payload := AuthRequest{KeyID: s.keyID, Secret: s.secret}

	req, err := newJSONRequest(s.ctx, http.MethodPost, endpoint, payload)
	if err != nil {
		return nil, err
	}

	token := new(oauth2.Token)

	err = do(s.HTTPClient, req, token)
	if err != nil {
		return nil, err
	}

	if token.Expiry.IsZero() && token.ExpiresIn > 0 {
		token.Expiry = time.Now().Add(time.Duration(token.ExpiresIn) * time.Second)
	}

	return token, nil
}
