package internal

import (
	"encoding/json"
	"fmt"
	"strings"
)

// APIError is the error response of the API.
type APIError struct {
	Errors []ErrorItem `json:"_error"`
}

func (a *APIError) Error() string {
	var parts []string

	for _, item := range a.Errors {
		parts = append(parts, fmt.Sprintf("%s: %s", item.Type, item.Message))
	}

	return strings.Join(parts, ", ")
}

type ErrorItem struct {
	Type    string `json:"_type"`
	Message string `json:"_message"`
	Affects any    `json:"_affects"`
}

type Zone struct {
	ID       int64  `json:"id"`
	Title    string `json:"_title"`
	Name     string `json:"name"`
	NameIDNA string `json:"name_idna"`
	Links    []Link `json:"_links"`
}

type Link struct {
	Href string `json:"href"`
	Rel  string `json:"rel"`
}

type APIResponse[D any] struct {
	Data D `json:"_data"`
}

type RecordType struct {
	Title string `json:"_title"`
}

type Record struct {
	ID         int64      `json:"id"`
	NamePrefix string     `json:"name_prefix"`
	Type       RecordType `json:"dns_rr_type"`
	RData      string     `json:"rdata"`
}

type RecordsResponse struct {
	Data []Record `json:"_data"`
}

type ZoneUpdate struct {
	Attributes Attributes `json:"_attributes"`
}

type Attributes struct {
	LogMessage string         `json:"_log_message"`
	Create     []RecordCreate `json:"_create"`
	Delete     []RecordDelete `json:"_delete"`
}

type RecordCreate struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	TTL   int    `json:"ttl"`
	RData string `json:"rdata"`
}

type RecordDelete struct {
	ID int64 `json:"id"`
}

type PagedQuery struct {
	Limit      int      `url:"_limit,omitempty"`
	Offset     int      `url:"_offset,omitempty"`
	Query      string   `url:"_query,omitempty"`
	Attributes []string `url:"_attributes,omitempty"`
}

func (q *PagedQuery) SetQuery(query any) error {
	d, err := json.Marshal(query)
	if err != nil {
		return err
	}

	q.Query = string(d)

	return nil
}

type ZoneQuery struct {
	ID       int64  `json:"id,omitempty"`
	NameIDNA string `json:"name_idna,omitempty"`
	Name     string `json:"name,omitempty"`
	ForFQDN  string `json:"for_fqdn,omitempty"`
}

type RecordQuery struct {
	ID         int64            `json:"id,omitempty"`
	NamePrefix string           `json:"name_prefix,omitempty"`
	TTL        int              `json:"ttl,omitempty"`
	MxRecords  string           `json:"mx_records,omitempty"`
	Data       string           `json:"rdata,omitempty"`
	Zone       *ZoneQuery       `json:"zone,omitempty"`
	Type       *RecordTypeQuery `json:"dns_rr_type,omitempty"`
}

type RecordTypeQuery struct {
	ID   int64  `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}
