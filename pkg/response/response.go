// Package response provides unified JSON response helpers for the Yantai framework.
//
// It defines three top-level functions 鈥?JSON, Error, and Page 鈥?that write
// a consistent JSON envelope to the http.ResponseWriter. The envelope format is:
//
//	Success: {"code": 0, "message": "ok", "data": ...}
//	Error:   {"code": 40001, "message": "...", "details": [...]}
//	Page:    {"code": 0, "message": "ok", "data": {"list": [...], "total": N, "page": P, "page_size": S}}
//
// The package imports only standard library packages and the framework's
// errors package, keeping it a Tier-0 foundation module.
package response

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/wumuhengze/Yantai/pkg/errors"
)

// successBody is the JSON structure for successful responses (code: 0).
type successBody struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// errorBody is the JSON structure for error responses.
type errorBody struct {
	Code    int                 `json:"code"`
	Message string              `json:"message"`
	Details []errors.FieldError `json:"details"`
}

// pageBody is the data payload for paginated responses.
type pageBody struct {
	List     any   `json:"list"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

// JSON writes a success response with HTTP 200.
//
// The response body has code=0, message="ok", and the provided data value.
// If data is nil it is serialized as JSON null.
func JSON(w http.ResponseWriter, r *http.Request, data any) {
	writeJSON(w, http.StatusOK, successBody{
		Code:    errors.CodeOK,
		Message: "ok",
		Data:    data,
	})
}

// Error writes an error response.
//
// If err is a *errors.BusinessError the response carries its code, message,
// details and the HTTP status derived from Code/100 (e.g. 40000 鈫?400).
// Otherwise the response uses CodeInternal (50000), err.Error() as the
// message, an empty details slice, and HTTP 500.
func Error(w http.ResponseWriter, r *http.Request, err error) {
	be, ok := err.(*errors.BusinessError)
	if ok {
		writeJSON(w, be.HTTPStatus(), errorBody{
			Code:    be.Code,
			Message: be.Message,
			Details: be.Details,
		})
		return
	}
	writeJSON(w, http.StatusInternalServerError, errorBody{
		Code:    errors.CodeInternal,
		Message: err.Error(),
		Details: []errors.FieldError{},
	})
}

// Page writes a paginated success response with HTTP 200.
//
// The data field is an object containing list, total, page, and page_size.
func Page(w http.ResponseWriter, r *http.Request, list any, total int64, page, pageSize int) {
	writeJSON(w, http.StatusOK, successBody{
		Code:    errors.CodeOK,
		Message: "ok",
		Data: pageBody{
			List:     list,
			Total:    total,
			Page:     page,
			PageSize: pageSize,
		},
	})
}

// writeJSON serializes v as JSON and writes it to w with the given status code.
//
// It sets the Content-Type header to application/json; charset=utf-8.
// Write errors are reported to stderr but never panic the caller.
func writeJSON(w http.ResponseWriter, statusCode int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		fmt.Fprintf(os.Stderr, "yantai/response: failed to write JSON response: %v\n", err)
	}
}
