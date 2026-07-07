package apperr

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestHTTPStatus(t *testing.T) {
	cases := map[Kind]int{
		KindInvalid:      http.StatusBadRequest,
		KindUnauthorized: http.StatusUnauthorized,
		KindForbidden:    http.StatusForbidden,
		KindNotFound:     http.StatusNotFound,
		KindConflict:     http.StatusConflict,
		KindInternal:     http.StatusInternalServerError,
	}
	for kind, want := range cases {
		if got := HTTPStatus(New(kind, "msg")); got != want {
			t.Errorf("HTTPStatus(%s) = %d, want %d", kind, got, want)
		}
	}
}

func TestHTTPStatus_UnknownErrorIs500(t *testing.T) {
	if got := HTTPStatus(errors.New("boom")); got != http.StatusInternalServerError {
		t.Errorf("HTTPStatus(plain error) = %d, want 500", got)
	}
}

func TestUserMessage_HidesInternalDetail(t *testing.T) {
	err := Wrap(errors.New("pq: connection refused"), KindInternal, "db.Query", "internal server error")
	if msg := UserMessage(err); msg != "internal server error" {
		t.Errorf("UserMessage leaked detail: %q", msg)
	}
	// The wrapped cause is still available for logs.
	if !errors.Is(err, err.Err) {
		t.Error("expected wrapped cause to be unwrappable")
	}
}

func TestUserMessage_UnclassifiedIsGeneric(t *testing.T) {
	if msg := UserMessage(fmt.Errorf("raw: %w", errors.New("x"))); msg != "internal server error" {
		t.Errorf("UserMessage(plain) = %q, want generic", msg)
	}
}
