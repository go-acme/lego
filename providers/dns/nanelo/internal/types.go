package internal

import (
	"encoding/json"
	"fmt"
)

type APIError struct {
	StatusCode int
	Message    string
}

func (a *APIError) Error() string {
	return fmt.Sprintf("%d: %s", a.StatusCode, a.Message)
}

type APIEnvelope struct {
	OK       bool            `json:"ok"`
	ErrorMsg string          `json:"error"`
	Result   json.RawMessage `json:"result"`
}

type RecordsEnvelope struct {
	Records []Record `json:"records"`
}

type ZonesEnvelope struct {
	Zones []string `json:"zones"`
}

type Record struct {
	Name  string `json:"name" url:"name,omitempty"`
	Type  string `json:"type" url:"type,omitempty"`
	Value string `json:"value" url:"value,omitempty"`
	TTL   int    `json:"ttl" url:"ttl,omitempty"`
}
