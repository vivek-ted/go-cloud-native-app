package route

import (
	"net/http"
	"time"

	"github.com/vivek-ted/go-cloud-native-app/api/controller"
	"github.com/vivek-ted/go-cloud-native-app/bootstrap"
	"github.com/vivek-ted/go-cloud-native-app/internal/repository"
	"github.com/vivek-ted/go-cloud-native-app/internal/usecase"
)

// NewLogoutRouter registers POST /v1/auth/logout behind the JWT middleware.
func NewLogoutRouter(app *bootstrap.Application, mux *http.ServeMux, protected Middleware) {
	tr := repository.NewTokenDenylistRepository(app.Redis)
	lc := &controller.LogoutController{
		LogoutUsecase: usecase.NewLogoutUsecase(tr, app.Env.ContextTimeout, time.Now),
		Logger:        app.Logger,
	}
	mux.Handle("POST /v1/auth/logout", protected(http.HandlerFunc(lc.Logout)))
}
