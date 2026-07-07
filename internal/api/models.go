package api

import (
	"time"
)

// Response represents the standardized DevSnap JSON API response.
type Response struct {
	Success     bool           `json:"success"`
	Data        any            `json:"data,omitempty"`
	Errors      []ErrorDetail  `json:"errors,omitempty"`
	ExecutionID string         `json:"execution_id,omitempty"`
	Timestamp   string         `json:"timestamp"`
}

// ErrorDetail provides structured error information.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ExecutionStatus represents the state of a background job.
type ExecutionStatus string

const (
	StatusPending   ExecutionStatus = "pending"
	StatusRunning   ExecutionStatus = "running"
	StatusCompleted ExecutionStatus = "completed"
	StatusFailed    ExecutionStatus = "failed"
)

// ExecutionRecord tracks a long-running background job.
type ExecutionRecord struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"` // "capture", "restore", "recover"
	Status    ExecutionStatus `json:"status"`
	Result    any             `json:"result,omitempty"`
	Error     string          `json:"error,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// NewResponse creates a new standard response.
func NewResponse(data any) *Response {
	return &Response{
		Success:   true,
		Data:      data,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

// NewErrorResponse creates a standard error response.
func NewErrorResponse(code, message string) *Response {
	return &Response{
		Success: false,
		Errors: []ErrorDetail{
			{
				Code:    code,
				Message: message,
			},
		},
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

// NewAcceptedResponse creates a response for a background job.
func NewAcceptedResponse(executionID string) *Response {
	return &Response{
		Success:     true,
		ExecutionID: executionID,
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	}
}
