package errors

import (
	"bytes"
	"context"
	"cybermedico/cmd/cybermedico/api/log"
	"cybermedico/layouts"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/ogen-go/ogen/ogenerrors"
)

var ErrNoop = errors.New("noop-error")

type HtmlError struct {
	Code       int
	Msg        string
	Err        error
	ButtonText string
	ButtonLink string
}

func (e HtmlError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}

	return e.Msg
}

// agentAPIPrefix is where the JSON API for coding agents lives (spec 003). Its
// errors are JSON instead of a redirect or an HTML page.
const agentAPIPrefix = "/api/agent/"

func ErrorHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, ErrNoop) {
		return
	}

	if strings.HasPrefix(r.URL.Path, agentAPIPrefix) {
		code, msg := agentError(err)
		logError(ctx, r, err, msg, code)
		writeJSONError(w, code, msg)

		return
	}

	_, isSecurityError := err.(*ogenerrors.SecurityError)

	if errors.Is(err, ogenerrors.ErrSecurityRequirementIsNotSatisfied) || isSecurityError {
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)

		return
	}

	title := "Something went wrong"
	body := "An unexpected error occurred. Please try again later."
	code := http.StatusInternalServerError
	buttonText := "Go back"
	buttonLink := "/"

	// Requests the generated code can't parse, like a malformed id in the URL, are
	// the caller's mistake and not a server error.
	var paramsErr *ogenerrors.DecodeParamsError
	var requestErr *ogenerrors.DecodeRequestError
	if errors.As(err, &paramsErr) || errors.As(err, &requestErr) {
		code = http.StatusBadRequest
		title = http.StatusText(code)
		body = "This request is not valid."
	}

	var htmlErr HtmlError
	if errors.As(err, &htmlErr) {
		if htmlErr.Code != 0 {
			code = htmlErr.Code
			title = http.StatusText(htmlErr.Code)
		}

		if htmlErr.Msg != "" {
			body = htmlErr.Msg
		}

		if htmlErr.ButtonText != "" {
			buttonText = htmlErr.ButtonText
		}

		if htmlErr.ButtonLink != "" {
			buttonLink = htmlErr.ButtonLink
		}
	}

	logError(ctx, r, err, body, code)

	var buff bytes.Buffer
	if err = layouts.Error(title, body, buttonText, buttonLink).Render(ctx, &buff); err != nil {
		log.Logger.Error("failed to render error page", "error", err)
		http.Error(w, body, code)

		return
	}

	w.WriteHeader(code)
	if _, err = w.Write(buff.Bytes()); err != nil {
		log.Logger.Error("failed to write error response", "error", err)
	}
}

// agentError picks the status and the message for an error on the agent API.
// Details of unexpected errors stay in the log.
func agentError(err error) (int, string) {
	_, isSecurityError := err.(*ogenerrors.SecurityError)
	if errors.Is(err, ogenerrors.ErrSecurityRequirementIsNotSatisfied) || isSecurityError {
		return http.StatusUnauthorized, "missing or invalid API key"
	}

	var paramsErr *ogenerrors.DecodeParamsError
	if errors.As(err, &paramsErr) {
		return http.StatusBadRequest, "invalid request: " + paramsErr.Err.Error()
	}

	var requestErr *ogenerrors.DecodeRequestError
	if errors.As(err, &requestErr) {
		return http.StatusBadRequest, "invalid request: " + requestErr.Err.Error()
	}

	var htmlErr HtmlError
	if errors.As(err, &htmlErr) && htmlErr.Code != 0 {
		return htmlErr.Code, htmlErr.Msg
	}

	return http.StatusInternalServerError, "internal error"
}

// writeJSONError answers with {"error": msg}, the same shape as ErrorResponse
// in openapi.yml.
func writeJSONError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)

	if err := json.NewEncoder(w).Encode(map[string]string{"error": msg}); err != nil {
		log.Logger.Error("failed to write error response", "error", err)
	}
}

// logError logs a failed request: client errors as warnings, the rest as errors.
func logError(ctx context.Context, r *http.Request, err error, msg string, code int) {
	level := slog.LevelError
	if code < http.StatusInternalServerError {
		level = slog.LevelWarn
	}

	log.Logger.Log(
		ctx,
		level,
		msg,
		slog.Group("request",
			slog.String("path", r.URL.Path),
			slog.String("method", r.Method),
		),
		slog.String("error", err.Error()),
		slog.Int("status_code", code),
	)
}

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	var buff bytes.Buffer
	if err := layouts.Error("Page Not Found", "The page you are looking for does not exist.", "Go back", "/").Render(r.Context(), &buff); err != nil {
		log.Logger.Error("failed to render not found page", "error", err)
		http.Error(w, "Not found", http.StatusNotFound)

		return
	}

	w.WriteHeader(http.StatusNotFound)
	if _, err := w.Write(buff.Bytes()); err != nil {
		log.Logger.Error("failed to write not found response", "error", err)
	}
}
