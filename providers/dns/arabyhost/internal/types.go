package internal

import "fmt"

// Record is a DNS record.
type Record struct {
	ID       string `json:"id,omitempty"`
	Type     string `json:"type"`
	Host     string `json:"host"`
	Value    string `json:"value"`
	Priority int    `json:"priority,omitempty"`
}

// RecordResponse is the response of the record creation.
type RecordResponse struct {
	Data struct {
		Domain string `json:"domain"`
		Record Record `json:"record"`
	} `json:"data"`
}

// APIError is an API error.
type APIError struct {
	Err struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (a *APIError) Error() string {
	return fmt.Sprintf("%s: %s", a.Err.Code, a.Err.Message)
}
