package internal

import (
	"context"
	"errors"
	"net/http"
	"os"

	"github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/internal/problems"
	"github.com/go-acme/lego/v5/log"
	"github.com/hashicorp/go-retryablehttp"
)

func NewRetryableClient(client *http.Client) *http.Client {
	retryClient := retryablehttp.NewClient()
	retryClient.RetryMax = 5
	retryClient.HTTPClient = client
	retryClient.CheckRetry = checkRetry
	retryClient.Logger = nil

	if _, v := os.LookupEnv("LEGO_DEBUG_ACME_HTTP_CLIENT"); v {
		retryClient.Logger = log.Default()
	}

	return retryClient.StandardClient()
}

func checkRetry(ctx context.Context, resp *http.Response, err error) (bool, error) {
	rt, policyErr := retryablehttp.ErrorPropagatedRetryPolicy(ctx, resp, err)

	// That happens on a network error, DNS failure, connection refused, TLS error or timeout.
	// It also happens when the context is canceled.
	if resp == nil {
		return rt, policyErr
	}

	if resp.StatusCode/100 == 2 || resp.Request.Method == http.MethodPost {
		return false, nil
	}

	errDetails := problems.ParseDetails(resp.Request, resp)

	details, ok := errors.AsType[*acme.ProblemDetails](errDetails)
	if !ok {
		return rt, policyErr
	}

	if details.Type == acme.BadNonceErrorType || details.Type == acme.AlreadyReplacedErrorType {
		return false, nil
	}

	return rt, nil
}
