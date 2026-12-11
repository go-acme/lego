package problems

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/internal/hheaders"
)

func ParseDetails(req *http.Request, resp *http.Response) error {
	retryAfter := hheaders.GetRetryAfter(resp)

	errorDetails := &acme.ProblemDetails{
		Method:     req.Method,
		URL:        req.URL.String(),
		RetryAfter: retryAfter,
		HTTPStatus: resp.StatusCode,
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		errorDetails.Type = "urn:lego:params:acme:error:unreadable"
		errorDetails.Detail = "Unable to read response body"

		return errors.Join(errorDetails, err)
	}

	err = json.Unmarshal(body, errorDetails)
	if err != nil {
		errorDetails.Type = "urn:lego:params:acme:error:unmarshal"
		errorDetails.Detail = string(body)

		return errors.Join(errorDetails, err)
	}

	if errorDetails.HTTPStatus == 0 {
		errorDetails.HTTPStatus = resp.StatusCode
	}

	// Check for errors we handle specifically
	switch errorDetails.Type {
	case acme.BadNonceErrorType:
		return &acme.NonceError{ProblemDetails: errorDetails}

	case acme.AlreadyReplacedErrorType:
		return &acme.AlreadyReplacedError{ProblemDetails: errorDetails}

	case acme.RateLimitedErrorType:
		return &acme.RateLimitedError{
			ProblemDetails: errorDetails,
			RetryAfter:     retryAfter,
		}

	default:
		return errorDetails
	}
}
