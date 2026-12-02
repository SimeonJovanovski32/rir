package errors

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ogen-go/ogen/ogenerrors"
)

func TestAgentErrorHandler(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		err      error
		wantCode int
		wantMsg  string
	}{
		{
			name:     "missing API key",
			path:     "/api/agent/doctors",
			err:      fmt.Errorf("security: %w", ogenerrors.ErrSecurityRequirementIsNotSatisfied),
			wantCode: http.StatusUnauthorized,
			wantMsg:  "missing or invalid API key",
		},
		{
			name:     "wrong API key",
			path:     "/api/agent/doctors/22222222-2222-2222-2222-222222222221/provision",
			err:      &ogenerrors.SecurityError{Security: "AgentApiKey", Err: errors.New("missing or invalid agent API key")},
			wantCode: http.StatusUnauthorized,
			wantMsg:  "missing or invalid API key",
		},
		{
			name:     "body that can't be decoded",
			path:     "/api/agent/doctors/22222222-2222-2222-2222-222222222221/provision",
			err:      &ogenerrors.DecodeRequestError{Err: errors.New("invalid: provision (field required)")},
			wantCode: http.StatusBadRequest,
			wantMsg:  "invalid request: invalid: provision (field required)",
		},
		{
			name:     "malformed id",
			path:     "/api/agent/doctors/not-a-uuid/availability",
			err:      &ogenerrors.DecodeParamsError{Err: errors.New("invalid UUID")},
			wantCode: http.StatusBadRequest,
			wantMsg:  "invalid request: invalid UUID",
		},
		{
			name:     "error with a status",
			path:     "/api/agent/doctors",
			err:      HtmlError{Code: http.StatusForbidden, Msg: "forbidden"},
			wantCode: http.StatusForbidden,
			wantMsg:  "forbidden",
		},
		{
			name:     "unexpected error keeps its details out of the response",
			path:     "/api/agent/doctors",
			err:      errors.New("db down"),
			wantCode: http.StatusInternalServerError,
			wantMsg:  "internal error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, tt.path, nil)
			w := httptest.NewRecorder()

			ErrorHandler(r.Context(), w, r, tt.err)

			if w.Code != tt.wantCode {
				t.Errorf("ErrorHandler(%s) status = %d, want %d", tt.path, w.Code, tt.wantCode)
			}
			if got := w.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("ErrorHandler(%s) Content-Type = %q, want application/json", tt.path, got)
			}

			var body struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("ErrorHandler(%s) body %q is not JSON: %v", tt.path, w.Body.String(), err)
			}
			if body.Error != tt.wantMsg {
				t.Errorf("ErrorHandler(%s) error = %q, want %q", tt.path, body.Error, tt.wantMsg)
			}
		})
	}
}

// The admin pages still send a visitor without a session to the login page.
func TestErrorHandlerRedirectsPagesToLogin(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	w := httptest.NewRecorder()

	ErrorHandler(r.Context(), w, r, ogenerrors.ErrSecurityRequirementIsNotSatisfied)

	if w.Code != http.StatusSeeOther {
		t.Errorf("ErrorHandler(/dashboard) status = %d, want %d", w.Code, http.StatusSeeOther)
	}
	if got := w.Header().Get("Location"); got != "/auth/login" {
		t.Errorf("ErrorHandler(/dashboard) Location = %q, want /auth/login", got)
	}
	if strings.Contains(w.Header().Get("Content-Type"), "json") {
		t.Errorf("ErrorHandler(/dashboard) answered with JSON")
	}
}
