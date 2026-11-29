package internal

import (
	"encoding/json"
	"fmt"
)

type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (a *APIError) Error() string {
	return fmt.Sprintf("%d: %s", a.Code, a.Message)
}

type ZonesResponse struct {
	Zones      []Zone      `json:"zones"`
	TotalCount json.Number `json:"totalCount"`
}

type Zone struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	State string `json:"state,omitempty"`
}

type RecordsResponse struct {
	Records    []Record    `json:"records"`
	TotalCount json.Number `json:"totalCount"`
}

type Record struct {
	Name string      `json:"name"`
	Type string      `json:"type"`
	TTL  json.Number `json:"ttl"`
	Data []string    `json:"rdata"`
}

type Pager struct {
	Page int `url:"page"`
	Size int `url:"pageSize,omitempty"`
}

type RecordFilter struct {
	Name string `url:"name,omitempty"`
	Type string `url:"type,omitempty"`
}

type UpsertRecordRequest struct {
	Record Record `json:"record"`
}
