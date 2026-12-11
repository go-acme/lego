package acme

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/go-acme/lego/v5/internal/hheaders"
)

func ParseProblemDetails(req *http.Request, resp *http.Response) error {
	retryAfter := hheaders.GetRetryAfter(resp)

	errorDetails := &ProblemDetails{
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
	case BadNonceErrorType:
		return &NonceError{ProblemDetails: errorDetails}

	case AlreadyReplacedErrorType:
		return &AlreadyReplacedError{ProblemDetails: errorDetails}

	case RateLimitedErrorType:
		return &RateLimitedError{
			ProblemDetails: errorDetails,
			RetryAfter:     retryAfter,
		}

	default:
		return errorDetails
	}
}
