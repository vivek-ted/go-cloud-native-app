package route

import (
	"net/http"
	"time"

	"github.com/vivek-ted/go-cloud-native-app/api/controller"
	"github.com/vivek-ted/go-cloud-native-app/bootstrap"
	"github.com/vivek-ted/go-cloud-native-app/internal/repository"
	"github.com/vivek-ted/go-cloud-native-app/internal/usecase"
)

// NewSignupRouter registers POST /v1/auth/register.
func NewSignupRouter(app *bootstrap.Application, mux *http.ServeMux) {
	ur := repository.NewUserRepository(app.Postgres)
	sc := &controller.SignupController{
		SignupUsecase: usecase.NewSignupUsecase(ur, newPasswordHasher(), app.Env.ContextTimeout, time.Now),
		Logger:        app.Logger,
	}
	mux.HandleFunc("POST /v1/auth/register", sc.Signup)
}
