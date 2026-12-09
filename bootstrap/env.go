// Package bootstrap builds the application at startup: settings from the environment,
// database connections, and the Application that holds them.
package bootstrap

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

const (
	defaultPort            = 8080
	defaultReadTimeout     = 5 * time.Second
	defaultWriteTimeout    = 10 * time.Second
	defaultIdleTimeout     = 60 * time.Second
	defaultShutdownTimeout = 10 * time.Second
	defaultJWTTTL          = time.Hour
	defaultContextTimeout  = 5 * time.Second

	minPort = 1
	maxPort = 65535

	// minJWTSecretBytes is the HMAC-SHA256 key size: shorter secrets weaken HS256.
	minJWTSecretBytes = 32
)

// Env holds the runtime settings, read from environment variables (12-factor style,
// which maps directly to Kubernetes env/Secrets).
type Env struct {
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
	// ContextTimeout bounds each usecase call (database and Redis work) per request.
	ContextTimeout time.Duration

	DatabaseURL string

	RedisAddr     string
	RedisPassword string

	JWTSecret []byte
	JWTTTL    time.Duration
}

// Addr returns the listen address for the configured port.
func (e Env) Addr() string {
	return fmt.Sprintf(":%d", e.Port)
}

// NewEnv builds an Env from the given lookup function (typically os.Getenv),
// applying defaults for unset optional values and failing on missing required ones.
func NewEnv(getenv func(string) string) (*Env, error) {
	port, err := parsePort(getenv("PORT"))
	if err != nil {
		return nil, err
	}

	jwtTTL, err := parsePositiveDuration("JWT_TTL", getenv("JWT_TTL"), defaultJWTTTL)
	if err != nil {
		return nil, err
	}

	contextTimeout, err := parsePositiveDuration("CONTEXT_TIMEOUT", getenv("CONTEXT_TIMEOUT"), defaultContextTimeout)
	if err != nil {
		return nil, err
	}

	jwtSecret, err := parseJWTSecret(getenv("JWT_SECRET"))
	if err != nil {
		return nil, err
	}

	databaseURL := getenv("DATABASE_URL")
	redisAddr := getenv("REDIS_ADDR")
	if err := requireAll(envVar{"DATABASE_URL", databaseURL}, envVar{"REDIS_ADDR", redisAddr}); err != nil {
		return nil, err
	}

	return &Env{
		Port:            port,
		ReadTimeout:     defaultReadTimeout,
		WriteTimeout:    defaultWriteTimeout,
		IdleTimeout:     defaultIdleTimeout,
		ShutdownTimeout: defaultShutdownTimeout,
		ContextTimeout:  contextTimeout,
		DatabaseURL:     databaseURL,
		RedisAddr:       redisAddr,
		RedisPassword:   getenv("REDIS_PASSWORD"),
		JWTSecret:       jwtSecret,
		JWTTTL:          jwtTTL,
	}, nil
}

// LoadDatabaseURL reads only DATABASE_URL, for tools (like migrations) that need nothing else.
func LoadDatabaseURL(getenv func(string) string) (string, error) {
	url := getenv("DATABASE_URL")
	if err := requireAll(envVar{"DATABASE_URL", url}); err != nil {
		return "", err
	}
	return url, nil
}

func parsePort(raw string) (int, error) {
	if raw == "" {
		return defaultPort, nil
	}

	port, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid PORT %q: must be a number", raw)
	}
	if port < minPort || port > maxPort {
		return 0, fmt.Errorf("invalid PORT %d: must be between %d and %d", port, minPort, maxPort)
	}

	return port, nil
}

func parsePositiveDuration(name, raw string, fallback time.Duration) (time.Duration, error) {
	if raw == "" {
		return fallback, nil
	}

	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: must be a duration like 15m or 1h", name, raw)
	}
	if d <= 0 {
		return 0, fmt.Errorf("invalid %s %q: must be positive", name, raw)
	}

	return d, nil
}

func parseJWTSecret(raw string) ([]byte, error) {
	if raw == "" {
		return nil, errors.New("JWT_SECRET is required")
	}
	if len(raw) < minJWTSecretBytes {
		return nil, fmt.Errorf("JWT_SECRET must be at least %d bytes", minJWTSecretBytes)
	}
	return []byte(raw), nil
}

type envVar struct {
	name  string
	value string
}

// requireAll reports every empty variable at once, so a misconfigured deploy shows all problems in one log line.
func requireAll(vars ...envVar) error {
	var missing []error
	for _, v := range vars {
		if v.value == "" {
			missing = append(missing, fmt.Errorf("%s is required", v.name))
		}
	}
	return errors.Join(missing...)
}
