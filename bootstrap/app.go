package bootstrap

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

// Application holds everything built once at startup and shared by all routes.
type Application struct {
	Env      *Env
	Postgres *pgxpool.Pool
	Redis    *goredis.Client
	Logger   *slog.Logger
}

// App loads settings and connects to every datastore. On error, anything already
// opened is closed again. Call Close when the application stops.
func App(ctx context.Context, getenv func(string) string, logger *slog.Logger) (*Application, error) {
	env, err := NewEnv(getenv)
	if err != nil {
		return nil, err
	}

	pool, err := NewPostgresDatabase(ctx, env)
	if err != nil {
		return nil, err
	}

	redisClient, err := NewRedisClient(ctx, env)
	if err != nil {
		pool.Close()
		return nil, err
	}

	return &Application{Env: env, Postgres: pool, Redis: redisClient, Logger: logger}, nil
}

// Close releases the datastore connections.
func (app *Application) Close() {
	if err := app.Redis.Close(); err != nil {
		app.Logger.Error("close redis", "error", err)
	}
	app.Postgres.Close()
}
