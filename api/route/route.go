// Package route registers every endpoint. Each feature has its own router file that
// wires repository → usecase → controller and registers the handler.
package route

import (
	"net/http"
	"time"

	"github.com/vivek-ted/go-cloud-native-app/api/middleware"
	"github.com/vivek-ted/go-cloud-native-app/bootstrap"
	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
	"github.com/vivek-ted/go-cloud-native-app/internal/repository"
	"github.com/vivek-ted/go-cloud-native-app/internal/usecase"
	"github.com/vivek-ted/go-cloud-native-app/util/passwordutil"
	"github.com/vivek-ted/go-cloud-native-app/util/tokenutil"
)

// Middleware wraps a handler, e.g. to require authentication.
type Middleware func(http.Handler) http.Handler

// Setup registers the public and the protected (JWT-required) routes on mux.
func Setup(app *bootstrap.Application, mux *http.ServeMux) {
	// All public APIs
	NewHealthRouter(app, mux)
	NewSignupRouter(app, mux)
	NewLoginRouter(app, mux)

	// Middleware to verify the access token
	protected := newJwtAuthMiddleware(app)

	// All private APIs
	NewLogoutRouter(app, mux, protected)
	NewProfileRouter(app, mux, protected)
}

func newJwtAuthMiddleware(app *bootstrap.Application) Middleware {
	authenticateUsecase := usecase.NewAuthenticateUsecase(
		newTokenManager(app),
		repository.NewTokenDenylistRepository(app.Redis),
		app.Env.ContextTimeout,
	)
	return middleware.JwtAuthMiddleware(authenticateUsecase, app.Logger)
}

// Collaborators shared by several routers.

func newTokenManager(app *bootstrap.Application) domain.TokenManager {
	return tokenutil.NewJWTManager(app.Env.JWTSecret, app.Env.JWTTTL, time.Now)
}

func newPasswordHasher() domain.PasswordHasher {
	return passwordutil.NewBcryptHasher(passwordutil.DefaultCost)
}
