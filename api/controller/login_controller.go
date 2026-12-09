package controller

import (
	"log/slog"
	"net/http"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
	"github.com/vivek-ted/go-cloud-native-app/util/httputil"
)

// LoginController serves login.
type LoginController struct {
	LoginUsecase domain.LoginUsecase
	Logger       *slog.Logger
}

// Login handles POST /v1/auth/login.
func (lc *LoginController) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	if err := httputil.DecodeJSON(w, r, &req); err != nil {
		writeBadJSON(w, err)
		return
	}

	resp, err := lc.LoginUsecase.Login(r.Context(), req)
	if err != nil {
		writeUsecaseError(w, r, lc.Logger, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store") // tokens must not be cached by proxies or browsers
	httputil.WriteJSON(w, http.StatusOK, resp)
}
