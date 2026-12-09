// Package middleware holds HTTP middleware.
package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
	"github.com/vivek-ted/go-cloud-native-app/util/httputil"
)

const bearerPrefix = "bearer "

type claimsKey struct{}

// JwtAuthMiddleware rejects requests without a valid "Authorization: Bearer <token>" header,
// and stores the verified claims in the request context for the next handler.
func JwtAuthMiddleware(authenticateUsecase domain.AuthenticateUsecase, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := bearerToken(r)
			if !ok {
				writeUnauthorized(w)
				return
			}

			claims, err := authenticateUsecase.Authenticate(r.Context(), token)
			if errors.Is(err, domain.ErrUnauthenticated) {
				writeUnauthorized(w)
				return
			}
			if err != nil {
				logger.ErrorContext(r.Context(), "authenticate request", "error", err)
				httputil.WriteError(w, http.StatusInternalServerError, "internal server error")
				return
			}

			ctx := context.WithValue(r.Context(), claimsKey{}, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ClaimsFromContext returns the claims stored by JwtAuthMiddleware.
func ClaimsFromContext(ctx context.Context) (domain.TokenClaims, bool) {
	claims, ok := ctx.Value(claimsKey{}).(domain.TokenClaims)
	return claims, ok
}

// bearerToken extracts the token; the "Bearer" scheme is case-insensitive (RFC 9110).
func bearerToken(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	if len(header) <= len(bearerPrefix) || !strings.EqualFold(header[:len(bearerPrefix)], bearerPrefix) {
		return "", false
	}
	token := strings.TrimSpace(header[len(bearerPrefix):])
	return token, token != ""
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="api"`)
	httputil.WriteError(w, http.StatusUnauthorized, domain.ErrUnauthenticated.Error())
}
