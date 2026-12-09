// Package httputil holds small JSON request/response helpers shared by controllers and middleware.
package httputil

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
)

// MaxBodyBytes caps request bodies so a client cannot exhaust memory.
const MaxBodyBytes = 1 << 20 // 1 MiB

// DecodeJSON reads exactly one JSON object into dst, rejecting unknown fields,
// trailing data and bodies over MaxBodyBytes.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxBodyBytes))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("body must contain a single JSON object")
	}
	return nil
}

// WriteJSON writes v as JSON with the given status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError writes {"error": message}.
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, domain.ErrorResponse{Error: message})
}
