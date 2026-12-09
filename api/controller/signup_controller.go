package controller

import (
	"log/slog"
	"net/http"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
	"github.com/vivek-ted/go-cloud-native-app/util/httputil"
)

// SignupController serves registration.
type SignupController struct {
	SignupUsecase domain.SignupUsecase
	Logger        *slog.Logger
}

// Signup handles POST /v1/auth/register.
func (sc *SignupController) Signup(w http.ResponseWriter, r *http.Request) {
	var req domain.SignupRequest
	if err := httputil.DecodeJSON(w, r, &req); err != nil {
		writeBadJSON(w, err)
		return
	}

	profile, err := sc.SignupUsecase.Signup(r.Context(), req)
	if err != nil {
		writeUsecaseError(w, r, sc.Logger, err)
		return
	}

	w.Header().Set("Location", "/v1/users/me")
	httputil.WriteJSON(w, http.StatusCreated, profile)
}
