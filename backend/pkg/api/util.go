package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	slogstrict "github.com/go-swiss/slog-strict"
	nethttpmw "github.com/oapi-codegen/nethttp-middleware"
)

type Map map[string]any

func SendJSONResponse(w http.ResponseWriter, r *http.Request, status int, body any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(body)
}

func NewRequestErrorHandlerFunc(l slogstrict.Logger) func(w http.ResponseWriter, r *http.Request, err error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		body := Map{"message": "bad request"}
		status := http.StatusBadRequest

		if err := SendJSONResponse(w, r, status, body); err != nil {
			l.Error(r.Context(), "failed to send JSON response from request error handler", err)
		}
	}
}
func NewResponseErrorHandlerFunc(l slogstrict.Logger) func(w http.ResponseWriter, r *http.Request, err error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		body := Map{"message": "internal server error"}
		status := http.StatusInternalServerError

		if err := SendJSONResponse(w, r, status, body); err != nil {
			l.Error(r.Context(), "failed to send JSON response from response error handler", err)
		}
	}
}

func NewHandlerErrorHandlerFunc(l slogstrict.Logger) func(w http.ResponseWriter, r *http.Request, err error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		message := "bad request"
		status := http.StatusBadRequest

		var invalidParamFormatErr *InvalidParamFormatError

		switch {
		case errors.As(err, &invalidParamFormatErr):
			message = fmt.Sprintf("%v: invalid parameter format for %q", message, invalidParamFormatErr.ParamName)
		default:
			l.Warn(r.Context(), "handling unexpected error in handler", slog.Any("err", err))
		}
		body := Map{"message": message}

		if err := SendJSONResponse(w, r, status, body); err != nil {
			l.Error(r.Context(), "failed to send JSON response from main handler error handler", err)
		}
	}
}

func NewMiddlewareErrorHandlerFunc(l slogstrict.Logger) nethttpmw.ErrorHandlerWithOpts {
	return func(ctx context.Context, err error, w http.ResponseWriter, r *http.Request, opts nethttpmw.ErrorHandlerOpts) {
		message := "bad request"
		status := opts.StatusCode

		var validationErr *openapi3filter.RequestError
		var schemaErr *openapi3.SchemaError

		switch {
		case errors.As(err, &validationErr) && errors.As(validationErr.Err, &schemaErr):
			message = fmt.Sprintf("%v for parameter %q", schemaErr.Reason, validationErr.Parameter.Name)
		default:
			l.Warn(ctx, "handling unexpected error in middleware", slog.Any("err", err))
		}

		body := Map{"message": message}
		SendJSONResponse(w, r, status, body)
	}
}

func NewErrorStruct(code, message string, details *map[string]any) struct {
	Code    string          `json:"code"`
	Details *map[string]any `json:"details"`
	Message string          `json:"message"`
} {
	if details == nil {
		details = &map[string]any{}
	}
	return struct {
		Code    string          `json:"code"`
		Details *map[string]any `json:"details"`
		Message string          `json:"message"`
	}{
		Code:    code,
		Details: details,
		Message: message,
	}
}

func InternalServerError(details *map[string]any) struct {
	Code    string          `json:"code"`
	Details *map[string]any `json:"details"`
	Message string          `json:"message"`
} {
	return NewErrorStruct("INTERNAL_SERVER_ERROR", "internal server error", details)
}

func NotFoundError(details *map[string]any) struct {
	Code    string          `json:"code"`
	Details *map[string]any `json:"details"`
	Message string          `json:"message"`
} {
	return NewErrorStruct("NOT_FOUND", "not found", details)
}

func BadRequestError(details *map[string]any) struct {
	Code    string          `json:"code"`
	Details *map[string]any `json:"details"`
	Message string          `json:"message"`
} {
	return NewErrorStruct("BAD_REQUEST", "bad request", details)
}
