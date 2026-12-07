package zerniov2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type ErrorIssue struct {
	Path    string `json:"path"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ZernioV2Error struct {
	Status    int
	Code      string
	Type      string
	Message   string
	Param     string
	Issues    []ErrorIssue
	Accepted  []string
	Details   map[string]any
	RequestID string
	Retryable bool
	DocURL    string
	Cause     error
}

func (e *ZernioV2Error) Error() string {
	text := fmt.Sprintf("zernio v2: %s (%s)", e.Message, e.Code)
	if e.Status > 0 {
		text = fmt.Sprintf("zernio v2: HTTP %d %s: %s", e.Status, e.Code, e.Message)
	}
	if e.RequestID != "" {
		text += " [request " + e.RequestID + "]"
	}
	return text
}

func (e *ZernioV2Error) Unwrap() error {
	return e.Cause
}

type errorEnvelope struct {
	Error *struct {
		Code      string         `json:"code"`
		Type      string         `json:"type"`
		Message   string         `json:"message"`
		Param     *string        `json:"param"`
		Issues    []ErrorIssue   `json:"issues"`
		Accepted  []string       `json:"accepted"`
		Details   map[string]any `json:"details"`
		RequestID string         `json:"requestId"`
		Retryable bool           `json:"retryable"`
		DocURL    string         `json:"docUrl"`
	} `json:"error"`
}

func errorFromResponse(response *http.Response, body []byte) *ZernioV2Error {
	headerRequestID := response.Header.Get("X-Request-Id")
	var envelope errorEnvelope
	if json.Unmarshal(body, &envelope) != nil || envelope.Error == nil || envelope.Error.Code == "" {
		return &ZernioV2Error{
			Status:    response.StatusCode,
			Code:      fmt.Sprintf("http_%d", response.StatusCode),
			Type:      "api_error",
			Message:   fallbackMessage(response, body),
			RequestID: headerRequestID,
		}
	}
	fields := envelope.Error
	failure := &ZernioV2Error{
		Status:    response.StatusCode,
		Code:      fields.Code,
		Type:      valueOr(fields.Type, "api_error"),
		Message:   valueOr(fields.Message, fmt.Sprintf("HTTP %d", response.StatusCode)),
		Issues:    fields.Issues,
		Accepted:  fields.Accepted,
		Details:   fields.Details,
		RequestID: valueOr(fields.RequestID, headerRequestID),
		Retryable: fields.Retryable,
		DocURL:    fields.DocURL,
	}
	if fields.Param != nil {
		failure.Param = *fields.Param
	}
	return failure
}

func fallbackMessage(response *http.Response, body []byte) string {
	var stringEnvelope struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &stringEnvelope) == nil && stringEnvelope.Error != "" {
		return stringEnvelope.Error
	}
	return strings.TrimSpace(fmt.Sprintf("HTTP %d %s", response.StatusCode, http.StatusText(response.StatusCode)))
}

type connectionFailure struct {
	cause      error
	timedOut   bool
	replaySafe bool
}

func connectionError(failure connectionFailure) *ZernioV2Error {
	if failure.timedOut {
		return &ZernioV2Error{
			Code:      "timeout",
			Type:      "connection_error",
			Message:   "The request timed out before the API answered",
			Retryable: failure.replaySafe,
			Cause:     failure.cause,
		}
	}
	return &ZernioV2Error{
		Code:      "network_error",
		Type:      "connection_error",
		Message:   "The API could not be reached: " + failure.cause.Error(),
		Retryable: failure.replaySafe,
		Cause:     failure.cause,
	}
}

func valueOr(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
