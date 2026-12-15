package rest

import (
	"encoding/json"
	"fmt"
)

type APIError struct {
	Message string `json:"error"`
	Major   int    `json:"code_major"`
	Minor   int    `json:"code_minor"`
}

func (a *APIError) Error() string {
	return fmt.Sprintf("major: %d, minor: %d, message: %s", a.Major, a.Minor, a.Message)
}

type DomainsResponse struct {
	Domains []Domain `json:"domains"`
	Count   int      `json:"count"`
}

type Domain struct {
	Name      string `json:"name"`
	Expire    string `json:"expire"`
	Autorenew string `json:"autorenew"`
}

type RecordsResponse struct {
	Domain  string   `json:"domain"`
	Records []Record `json:"records"`
}

type Record struct {
	ID       string `json:"id,omitempty"`
	Name     string `json:"name,omitempty"`
	Type     string `json:"type"`
	Content  string `json:"content"`
	Priority int    `json:"prio,omitempty"`
	TTL      int    `json:"ttl,omitempty"`
}

// CreateRecordResponse the response of a record creation.
type CreateRecordResponse struct {
	Domain string `json:"domain"`

	// NOTE(ldez): the API says it is a string, the reality seems to be an integer.
	// But we cannot be sure if this behavior is consistent or not.
	RecordID json.Number `json:"record_id"`
}
