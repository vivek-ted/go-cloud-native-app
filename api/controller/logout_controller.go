package controller

import (
	"log/slog"
	"net/http"

	"github.com/vivek-ted/go-cloud-native-app/api/middleware"
	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
)

// LogoutController serves logout. Its route must run behind middleware.JwtAuthMiddleware.
type LogoutController struct {
	LogoutUsecase domain.LogoutUsecase
	Logger        *slog.Logger
}

// Logout handles POST /v1/auth/logout.
func (lc *LogoutController) Logout(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeUsecaseError(w, r, lc.Logger, domain.ErrUnauthenticated)
		return
	}

	if err := lc.LogoutUsecase.Logout(r.Context(), claims); err != nil {
		writeUsecaseError(w, r, lc.Logger, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
