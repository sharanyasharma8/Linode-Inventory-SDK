package linode

import (
	"encoding/json"
	"fmt"
	"strings"
)

type APIError struct {
	StatusCode int
	Errors     []APIErrorReason
}

type APIErrorReason struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

func (e *APIError) Error() string {
	if len(e.Errors) == 0 {
		return fmt.Sprintf("Linode API returned HTTP %d", e.StatusCode)
	}

	messages := make([]string, 0, len(e.Errors))
	for _, item := range e.Errors {
		if item.Field == "" {
			messages = append(messages, item.Reason)
		} else {
			messages = append(messages, item.Field+": "+item.Reason)
		}
	}
	return fmt.Sprintf("Linode API returned HTTP %d: %s", e.StatusCode, strings.Join(messages, "; "))
}

func (e *APIError) Is(target error) bool {
	switch e.StatusCode {
	case 401:
		return target == ErrUnauthorized
	case 403:
		return target == ErrPermissionDenied
	case 404:
		return target == ErrNotFound
	case 422:
		return target == ErrValidation
	case 429:
		return target == ErrRateLimited
	default:
		return e.StatusCode >= 500 && target == ErrServer
	}
}

func newAPIError(status int, body []byte) *APIError {
	apiErr := &APIError{StatusCode: status}
	var response struct {
		Errors []APIErrorReason `json:"errors"`
	}
	if len(body) > 0 {
		_ = json.Unmarshal(body, &response)
	}
	apiErr.Errors = response.Errors
	return apiErr
}
