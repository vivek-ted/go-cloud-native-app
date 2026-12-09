package route

import (
	"net/http"
	"time"

	"github.com/vivek-ted/go-cloud-native-app/api/controller"
	"github.com/vivek-ted/go-cloud-native-app/bootstrap"
	"github.com/vivek-ted/go-cloud-native-app/internal/repository"
	"github.com/vivek-ted/go-cloud-native-app/internal/usecase"
)

// NewProfileRouter registers GET /v1/users/me behind the JWT middleware.
func NewProfileRouter(app *bootstrap.Application, mux *http.ServeMux, protected Middleware) {
	ur := repository.NewUserRepository(app.Postgres)
	pc := &controller.ProfileController{
		ProfileUsecase: usecase.NewProfileUsecase(ur, app.Env.ContextTimeout, time.Now),
		Logger:         app.Logger,
	}
	mux.Handle("GET /v1/users/me", protected(http.HandlerFunc(pc.Fetch)))
}
