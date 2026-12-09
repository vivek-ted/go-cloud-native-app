package controller

import (
	"log/slog"
	"net/http"

	"github.com/vivek-ted/go-cloud-native-app/api/middleware"
	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
	"github.com/vivek-ted/go-cloud-native-app/util/httputil"
)

// ProfileController serves the current user's profile. Its route must run behind middleware.JwtAuthMiddleware.
type ProfileController struct {
	ProfileUsecase domain.ProfileUsecase
	Logger         *slog.Logger
}

// Fetch handles GET /v1/users/me.
func (pc *ProfileController) Fetch(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeUsecaseError(w, r, pc.Logger, domain.ErrUnauthenticated)
		return
	}

	profile, err := pc.ProfileUsecase.GetProfileByID(r.Context(), claims.UserID)
	if err != nil {
		writeUsecaseError(w, r, pc.Logger, err)
		return
	}

	httputil.WriteJSON(w, http.StatusOK, profile)
}
