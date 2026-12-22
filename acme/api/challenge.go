package api

import (
	"context"
	"errors"

	"github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/internal/hheaders"
)

type ChallengeService service

// New Creates a challenge.
func (c *ChallengeService) New(ctx context.Context, chlgURL string) (acme.ExtendedChallenge, error) {
	// Challenge initiation is done by sending a JWS payload containing the trivial JSON object `{}`.
	// We use an empty struct instance as the postJSON payload here to achieve this result.
	// https://www.rfc-editor.org/info/rfc8555/#section-7.5.1
	return c.NewWithPayload(ctx, chlgURL, struct{}{})
}

// NewWithPayload Creates a challenge by sending a specific JSON payload.
// - https://www.rfc-editor.org/info/rfc8555/#section-7.5.1
func (c *ChallengeService) NewWithPayload(ctx context.Context, chlgURL string, payload any) (acme.ExtendedChallenge, error) {
	if chlgURL == "" {
		return acme.ExtendedChallenge{}, errors.New("challenge[new]: empty URL")
	}

	if payload == nil {
		payload = struct{}{}
	}

	var chlng acme.ExtendedChallenge

	resp, err := c.core.post(ctx, chlgURL, payload, &chlng)
	if err != nil {
		return acme.ExtendedChallenge{}, err
	}

	chlng.AuthorizationURL = hheaders.GetLink(resp.Header, "up")
	chlng.RetryAfter = hheaders.GetRetryAfter(resp)

	return chlng, nil
}

// Get Gets a challenge.
func (c *ChallengeService) Get(ctx context.Context, chlgURL string) (acme.ExtendedChallenge, error) {
	if chlgURL == "" {
		return acme.ExtendedChallenge{}, errors.New("challenge[get]: empty URL")
	}

	var chlng acme.ExtendedChallenge

	resp, err := c.core.postAsGet(ctx, chlgURL, &chlng)
	if err != nil {
		return acme.ExtendedChallenge{}, err
	}

	chlng.AuthorizationURL = hheaders.GetLink(resp.Header, "up")
	chlng.RetryAfter = hheaders.GetRetryAfter(resp)

	return chlng, nil
}
