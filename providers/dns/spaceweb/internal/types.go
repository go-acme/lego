package internal

import (
	"encoding/json"
	"fmt"
)

// errCode2FARequired is the error code returned by getToken when the 2FA is enabled.
const errCode2FARequired = -32401

type APIRequest struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

func newAPIRequest(method string, params any) APIRequest {
	return APIRequest{JSONRPC: "2.0", Method: method, Params: params}
}

type APIResponse[T any] struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      string    `json:"id,omitempty"`
	Result  T         `json:"result"`
	Error   *APIError `json:"error,omitempty"`
}

type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (a *APIError) Error() string {
	return fmt.Sprintf("%d: %s", a.Code, a.Message)
}

type Credentials struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type TwoFACode struct {
	Code string `json:"code"`
}

type DomainParams struct {
	Domain string `json:"domain"`
}

type EditTxtParams struct {
	Domain    string      `json:"domain"`
	Action    string      `json:"action"`
	Index     json.Number `json:"index,omitempty"`
	SubDomain string      `json:"subDomain,omitempty"`
	Value     string      `json:"value,omitempty"`
}

type Record struct {
	// The API documentation describes the index as a string, but the examples use a number.
	Index    json.Number `json:"index"`
	Name     string      `json:"name,omitempty"`
	Domain   string      `json:"domain,omitempty"`
	Type     string      `json:"type,omitempty"`
	Category string      `json:"category,omitempty"`
	Value    string      `json:"value,omitempty"`
}
