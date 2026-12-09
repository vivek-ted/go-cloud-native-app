package bootstrap

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"

	"github.com/vivek-ted/go-cloud-native-app/datastore/postgres"
	"github.com/vivek-ted/go-cloud-native-app/datastore/redis"
)

// connectTimeout bounds how long startup waits for each datastore.
const connectTimeout = 10 * time.Second

// NewPostgresDatabase opens the PostgreSQL pool and checks it is reachable.
func NewPostgresDatabase(ctx context.Context, env *Env) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	return postgres.Connect(ctx, env.DatabaseURL)
}

// NewRedisClient opens the Redis client and checks it is reachable.
func NewRedisClient(ctx context.Context, env *Env) (*goredis.Client, error) {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	return redis.Connect(ctx, env.RedisAddr, env.RedisPassword)
}
