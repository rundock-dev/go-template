// Package respond writes JSON HTTP responses. It lives in pkg/ because it is
// generic and import-safe: it depends only on the standard library and knows
// nothing about this application's domain or error types.
package respond

import (
	"encoding/json"
	"net/http"
)

// JSON writes v as a JSON body with the given status code. A nil v writes only
// the status (useful for 204 No Content).
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	// Headers are already sent; an encode error can only be logged by the caller
	// via a wrapped ResponseWriter, so best-effort is acceptable here.
	_ = json.NewEncoder(w).Encode(v)
}
