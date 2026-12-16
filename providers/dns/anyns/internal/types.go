package internal

import "fmt"

type APIError struct {
	Code    string `json:"error"`
	Message string `json:"message"`
}

func (a *APIError) Error() string {
	return fmt.Sprintf("%s: %s", a.Code, a.Message)
}

type Payload struct {
	FQDN  string `json:"fqdn"`
	Value string `json:"value"`
}

type APIResponse struct {
	Code int `json:"code"`
}
