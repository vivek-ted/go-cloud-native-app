package route

import (
	"net/http"
	"time"

	"github.com/vivek-ted/go-cloud-native-app/api/controller"
	"github.com/vivek-ted/go-cloud-native-app/bootstrap"
	"github.com/vivek-ted/go-cloud-native-app/internal/repository"
	"github.com/vivek-ted/go-cloud-native-app/internal/usecase"
)

// NewLoginRouter registers POST /v1/auth/login.
func NewLoginRouter(app *bootstrap.Application, mux *http.ServeMux) {
	ur := repository.NewUserRepository(app.Postgres)
	lc := &controller.LoginController{
		LoginUsecase: usecase.NewLoginUsecase(ur, newPasswordHasher(), newTokenManager(app), app.Env.ContextTimeout, time.Now),
		Logger:       app.Logger,
	}
	mux.HandleFunc("POST /v1/auth/login", lc.Login)
}
