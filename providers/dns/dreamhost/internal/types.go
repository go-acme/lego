package internal

import (
	"strings"
	"time"
)

const (
	StatusScheduled = "scheduled"
	StatusSuccess   = "success"
	StatusFailure   = "failure"
	StatusDied      = "died"
	StatusKilled    = "killed"
	StatusCanceled  = "canceled"
)

type APIError struct {
	Code                string        `json:"code"`
	Message             string        `json:"message"`
	CorrelationID       string        `json:"correlationId"`
	RequiredPermissions []string      `json:"requiredPermissions"`
	Details             []ErrorDetail `json:"details"`
}

func (a *APIError) Error() string {
	var b strings.Builder

	b.WriteString(a.Code + ": " + a.Message)

	if len(a.RequiredPermissions) > 0 {
		b.WriteString("; required permissions: " + strings.Join(a.RequiredPermissions, ", "))
	}

	for _, detail := range a.Details {
		b.WriteString("; " + detail.Code + ": " + detail.Field)

		if detail.Message != "" {
			b.WriteString(": " + detail.Message)
		}
	}

	if a.CorrelationID != "" {
		b.WriteString(" (correlationId: " + a.CorrelationID + ")")
	}

	return b.String()
}

type ErrorDetail struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type APIResponse struct {
	Status      string    `json:"status"`
	TaskID      string    `json:"taskId"`
	CreatedAt   time.Time `json:"createdAt"`
	CompletedAt time.Time `json:"completedAt"`
}

type CreateRecordRequest struct {
	Records []DNSRecordInput `json:"records"`
}

type DNSRecordInput struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Fields Fields `json:"fields"`
}

type Fields struct {
	Content string `json:"content"`
}

type DeleteRecordRequest struct {
	Record DNSRecordCriteria `json:"record"`
}

type DNSRecordCriteria struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Value string `json:"value"`
}
