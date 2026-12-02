package internal

import "fmt"

type APIError struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
}

func (a *APIError) Error() string {
	return fmt.Sprintf("%d: %s", a.StatusCode, a.Message)
}

type APIResponse[D any] struct {
	Data D `json:"data"`
}

type Record struct {
	ID       int64  `json:"recordId,omitempty"`
	Name     string `json:"name,omitempty"`
	Type     string `json:"type"`
	TTL      int    `json:"ttl"`
	Priority int    `json:"prio"`
	Data     string `json:"data"`
}
