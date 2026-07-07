package http

import (
	"net/http"

	"github.com/rundock-dev/go-template/internal/apperr"
	"github.com/rundock-dev/go-template/pkg/respond"
)

// writeError maps an application error to its HTTP status and a user-safe body.
// This is the single place the transport layer turns errors into responses.
func writeError(w http.ResponseWriter, err error) {
	respond.JSON(w, apperr.HTTPStatus(err), map[string]any{
		"error": map[string]any{
			"message": apperr.UserMessage(err),
		},
	})
}
