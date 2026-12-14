// Package config loads and validates runtime configuration from the
// environment. Secrets are never hard-coded: everything comes from env vars
// (typically exported from a local .env file).
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Defaults used when an environment variable is unset or empty.
const (
	DefaultPort               = "8080"
	DefaultAppEnv             = "development"
	DefaultShutdownTimeout    = 10 * time.Second
	DefaultCORSAllowedOrigins = "http://localhost:5173,http://127.0.0.1:5173"

	// Token lifetimes. Access tokens stay short-lived; refresh tokens outlive
	// them and are rotated on every refresh.
	DefaultAccessTokenTTL  = 15 * time.Minute
	DefaultRefreshTokenTTL = 7 * 24 * time.Hour

	// Connection pool defaults.
	DefaultDBMaxConns        = int32(10)
	DefaultDBMinConns        = int32(2)
	DefaultDBConnMaxLifetime = time.Hour
	DefaultDBConnMaxIdleTime = 15 * time.Minute
	DefaultDBHealthTimeout   = 2 * time.Second

	// JWTSecretMinLength is the minimum accepted signing key length.
	JWTSecretMinLength = 32
)

// Config holds the validated runtime configuration of the API server.
type Config struct {
	// Port is the TCP port to listen on (the server binds 0.0.0.0:Port).
	Port string
	// AppEnv is "development" or "production".
	AppEnv string
	// CORSAllowedOrigins lists origins permitted to call the API from a browser.
	CORSAllowedOrigins []string
	// ShutdownTimeout bounds graceful shutdown.
	ShutdownTimeout time.Duration

	// DatabaseURL is a PostgreSQL connection string (pgx format).
	DatabaseURL string
	// DBMaxConns / DBMinConns bound the pgx connection pool.
	DBMaxConns int32
	DBMinConns int32
	// DBConnMaxLifetime / DBConnMaxIdleTime recycle pooled connections.
	DBConnMaxLifetime time.Duration
	DBConnMaxIdleTime time.Duration
	// DBHealthTimeout bounds the readiness ping used by the health endpoint.
	DBHealthTimeout time.Duration

	// JWTSecret signs access and refresh tokens (HS256). Never logged.
	JWTSecret []byte
	// AccessTokenTTL / RefreshTokenTTL control token lifetimes.
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	// CookieSecure marks session cookies Secure (enabled in production).
	CookieSecure bool

	// AutoMigrate applies pending migrations at startup.
	AutoMigrate bool
	// MigrationsDir is where the SQL migration files live.
	MigrationsDir string
	// UploadDir is where uploaded CVs are stored on disk.
	UploadDir string
	// StaticDir is the built frontend (e.g. frontend/dist). When set, the API
	// serves the single-page app from the same origin, which keeps session
	// cookies first-party — the topology mobile browsers accept. Empty (the
	// default) disables static serving entirely.
	StaticDir string
}

// Load reads configuration from the environment and validates it.
// A local .env file is loaded first (when present) so `make api` works after
// `cp .env.example .env`; real environment variables always take precedence.
func Load() (Config, error) {
	if err := loadEnvFile(EnvFile); err != nil {
		return Config{}, err
	}

	appEnv := strings.TrimSpace(getenv("APP_ENV", DefaultAppEnv))

	cfg := Config{
		Port:               strings.TrimSpace(getenv("PORT", DefaultPort)),
		AppEnv:             appEnv,
		CORSAllowedOrigins: splitCSV(getenv("CORS_ALLOWED_ORIGINS", DefaultCORSAllowedOrigins)),
		ShutdownTimeout:    DefaultShutdownTimeout,

		DatabaseURL:       strings.TrimSpace(os.Getenv("DATABASE_URL")),
		DBMaxConns:        DefaultDBMaxConns,
		DBMinConns:        DefaultDBMinConns,
		DBConnMaxLifetime: DefaultDBConnMaxLifetime,
		DBConnMaxIdleTime: DefaultDBConnMaxIdleTime,
		DBHealthTimeout:   DefaultDBHealthTimeout,

		AccessTokenTTL:  DefaultAccessTokenTTL,
		RefreshTokenTTL: DefaultRefreshTokenTTL,
		// Cookies must be Secure in production; plain HTTP in local dev cannot
		// carry Secure cookies, so the default follows APP_ENV.
		CookieSecure: appEnv == "production",

		AutoMigrate:   true,
		MigrationsDir: strings.TrimSpace(getenv("MIGRATIONS_DIR", filepath.Join("database", "migrations"))),
		UploadDir:     strings.TrimSpace(getenv("UPLOAD_DIR", filepath.Join("var", "uploads", "cvs"))),
		// Empty by default: static serving is opt-in so an API-only
		// deployment keeps its current behaviour exactly.
		StaticDir: strings.TrimSpace(getenv("STATIC_DIR", "")),
	}

	if err := validatePort(cfg.Port); err != nil {
		return Config{}, err
	}
	switch appEnv {
	case "development", "production":
	default:
		return Config{}, fmt.Errorf("APP_ENV must be \"development\" or \"production\", got %q", appEnv)
	}
	if len(cfg.CORSAllowedOrigins) == 0 {
		return Config{}, fmt.Errorf("CORS_ALLOWED_ORIGINS must contain at least one origin")
	}

	// ---------------------------------------------------------- database ----
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required, e.g. postgres://user:pass@localhost:5432/db?sslmode=disable")
	}
	if err := secondsVar("SHUTDOWN_TIMEOUT_SECONDS", &cfg.ShutdownTimeout); err != nil {
		return Config{}, err
	}
	if err := int32Var("DB_MAX_CONNS", &cfg.DBMaxConns, 1, 1000); err != nil {
		return Config{}, err
	}
	if err := int32Var("DB_MIN_CONNS", &cfg.DBMinConns, 0, 1000); err != nil {
		return Config{}, err
	}
	if cfg.DBMinConns > cfg.DBMaxConns {
		return Config{}, fmt.Errorf("DB_MIN_CONNS (%d) must not exceed DB_MAX_CONNS (%d)", cfg.DBMinConns, cfg.DBMaxConns)
	}
	if err := durationVar("DB_CONN_MAX_LIFETIME", &cfg.DBConnMaxLifetime, time.Second); err != nil {
		return Config{}, err
	}
	if err := durationVar("DB_CONN_MAX_IDLE_TIME", &cfg.DBConnMaxIdleTime, time.Second); err != nil {
		return Config{}, err
	}

	// ------------------------------------------------------- authentication --
	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if secret == "" {
		return Config{}, fmt.Errorf("JWT_SECRET is required (generate one with: openssl rand -base64 48)")
	}
	if len(secret) < JWTSecretMinLength {
		return Config{}, fmt.Errorf("JWT_SECRET must be at least %d characters, got %d", JWTSecretMinLength, len(secret))
	}
	cfg.JWTSecret = []byte(secret)

	if err := durationVar("ACCESS_TOKEN_TTL", &cfg.AccessTokenTTL, time.Second); err != nil {
		return Config{}, err
	}
	if err := durationVar("REFRESH_TOKEN_TTL", &cfg.RefreshTokenTTL, time.Second); err != nil {
		return Config{}, err
	}
	if cfg.AccessTokenTTL > cfg.RefreshTokenTTL {
		return Config{}, fmt.Errorf("ACCESS_TOKEN_TTL (%s) must not exceed REFRESH_TOKEN_TTL (%s)",
			cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	}
	if v, ok := lookupBool("COOKIE_SECURE"); ok {
		cfg.CookieSecure = v
	}
	if v, ok := lookupBool("AUTO_MIGRATE"); ok {
		cfg.AutoMigrate = v
	}
	if cfg.MigrationsDir == "" {
		return Config{}, fmt.Errorf("MIGRATIONS_DIR must not be empty")
	}
	if cfg.UploadDir == "" {
		return Config{}, fmt.Errorf("UPLOAD_DIR must not be empty")
	}

	return cfg, nil
}

// Addr returns the listen address, bound to all interfaces as required for
// containerised / LAN development setups.
func (c Config) Addr() string {
	return "0.0.0.0:" + c.Port
}

// OriginAllowed reports whether the given request origin may use CORS.
func (c Config) OriginAllowed(origin string) bool {
	if origin == "" {
		return false
	}
	for _, allowed := range c.CORSAllowedOrigins {
		if allowed == "*" || strings.EqualFold(allowed, origin) {
			return true
		}
	}
	return false
}

// IsProduction reports whether the process runs in production mode.
func (c Config) IsProduction() bool { return c.AppEnv == "production" }

// StoreConfig projects the database-related settings used by the store layer.
func (c Config) StoreConfig() StoreConfig {
	return StoreConfig{
		DatabaseURL:     c.DatabaseURL,
		MaxConns:        c.DBMaxConns,
		MinConns:        c.DBMinConns,
		ConnMaxLifetime: c.DBConnMaxLifetime,
		ConnMaxIdleTime: c.DBConnMaxIdleTime,
		HealthTimeout:   c.DBHealthTimeout,
	}
}

// StoreConfig is the database settings subset consumed by internal/store.
type StoreConfig struct {
	DatabaseURL     string
	MaxConns        int32
	MinConns        int32
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	HealthTimeout   time.Duration
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}

// lookupBool reads an optional boolean env var.
func lookupBool(key string) (bool, bool) {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return false, false
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(v))
	if err != nil {
		return false, false
	}
	return parsed, true
}

// durationVar parses "<int><unit>" durations such as "15m" or "168h".
func durationVar(key string, dst *time.Duration, min time.Duration) error {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return nil
	}
	parsed, err := time.ParseDuration(v)
	if err != nil || parsed < min {
		return fmt.Errorf("%s must be a duration of at least %s (e.g. 15m), got %q", key, min, v)
	}
	*dst = parsed
	return nil
}

// secondsVar parses an optional whole-second env var (e.g. "10").
func secondsVar(key string, dst *time.Duration) error {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fmt.Errorf("%s must be a positive integer number of seconds, got %q", key, v)
	}
	*dst = time.Duration(n) * time.Second
	return nil
}

// int32Var parses an optional bounded integer env var.
func int32Var(key string, dst *int32, min, max int32) error {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return nil
	}
	n, err := strconv.ParseInt(v, 10, 32)
	if err != nil || n < int64(min) || n > int64(max) {
		return fmt.Errorf("%s must be an integer between %d and %d, got %q", key, min, max, v)
	}
	*dst = int32(n)
	return nil
}

func splitCSV(value string) []string {
	var out []string
	for _, part := range strings.Split(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func validatePort(port string) error {
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("PORT must be an integer between 1 and 65535, got %q", port)
	}
	return nil
}
