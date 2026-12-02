package internal

import "fmt"

type ErrorEnvelope struct {
	APIError *APIError `json:"error"`
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (a *APIError) Error() string {
	return fmt.Sprintf("%s: %s", a.Code, a.Message)
}

type Payload struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type APIResponse struct {
	Changed bool     `json:"changed"`
	Name    string   `json:"name"`
	Zone    string   `json:"zone"`
	Values  []string `json:"values"`
}
