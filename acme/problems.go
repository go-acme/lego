package acme

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/go-acme/lego/v5/log"
)

func ParseProblemDetails(req *http.Request, resp *http.Response) error {
	retryAfter := GetRetryAfter(resp)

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

// GetRetryAfter get the value of the header `Retry-After`.
func GetRetryAfter(resp *http.Response) time.Duration {
	if resp == nil {
		return 0
	}

	retryAfter, err := parseRetryAfter(resp.Header.Get("Retry-After"))
	if err != nil {
		log.Warn("Failed to parse Retry-After header.", log.ErrorAttr(err))
	}

	return retryAfter
}

// parseRetryAfter parses the Retry-After header value according to RFC 7231.
// The header can be either delay-seconds (numeric) or HTTP-date (RFC 1123 format).
// https://datatracker.ietf.org/doc/html/rfc7231#section-7.1.3
// Returns the duration until the retry time.
func parseRetryAfter(value string) (time.Duration, error) {
	if value == "" {
		return 0, nil
	}

	if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
		return time.Duration(seconds) * time.Second, nil
	}

	if retryTime, err := time.Parse(time.RFC1123, value); err == nil {
		duration := time.Until(retryTime)
		if duration < 0 {
			return 0, nil
		}

		return duration, nil
	}

	return 0, fmt.Errorf("invalid Retry-After value: %q", value)
}
