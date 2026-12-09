package controller

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
	"github.com/vivek-ted/go-cloud-native-app/util/httputil"
)

// writeUsecaseError maps domain errors to HTTP responses. Anything unexpected is
// logged with full detail but answered with a generic 500, so internals never leak.
func writeUsecaseError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	var validationErr *domain.ValidationError

	switch {
	case errors.As(err, &validationErr):
		httputil.WriteJSON(w, http.StatusBadRequest, domain.ErrorResponse{
			Error:  "validation failed",
			Fields: validationErr.Fields,
		})
	case errors.Is(err, domain.ErrEmailTaken):
		httputil.WriteError(w, http.StatusConflict, domain.ErrEmailTaken.Error())
	case errors.Is(err, domain.ErrInvalidCredentials):
		httputil.WriteError(w, http.StatusUnauthorized, domain.ErrInvalidCredentials.Error())
	case errors.Is(err, domain.ErrUserNotFound), errors.Is(err, domain.ErrUnauthenticated):
		// e.g. a valid token for a user that no longer exists: treated as an invalid token.
		httputil.WriteError(w, http.StatusUnauthorized, domain.ErrUnauthenticated.Error())
	default:
		logger.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeBadJSON(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		httputil.WriteError(w, http.StatusRequestEntityTooLarge, "request body too large")
		return
	}
	httputil.WriteError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
}
