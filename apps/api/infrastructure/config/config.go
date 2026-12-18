// Package config loads application configuration from environment variables
// (optionally seeded from a .env file).
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config is the whole application configuration.
type Config struct {
	AppEnv   string
	HTTPPort int
	// Location is the single timezone of the whole system (PRD BR-T).
	Location *time.Location
	// DocsEnabled serves Scalar/Swagger UI (engine/plugin-docs) at /docs.
	DocsEnabled bool
	// Mode "maintenance" makes every request return 503 (engine/plugin-maintenance).
	Mode string
	// CORSOrigins: allowed browser origins when the web app is on another
	// origin (engine/plugin-cors). Empty = same-origin only (dev uses a proxy).
	CORSOrigins []string
	// JWTSecret signs access tokens. Required outside development.
	JWTSecret []byte
	// CookieSecure marks auth cookies Secure (HTTPS only). Off only in development.
	CookieSecure bool
	// SSEHeartbeat is how often a club stream sends a heartbeat and checks the
	// session again (RT-S6, default 25s). Shorter only in tests.
	SSEHeartbeat time.Duration
	// WSHeartbeat is how often a club WebSocket is pinged and checks the
	// session again (RT-W7, default 20s); a connection silent for 1.5 times
	// this (30s) is dropped. Shorter only in tests.
	WSHeartbeat time.Duration
	DB          DBConfig
	Storage     StorageConfig
}

// DBConfig holds Postgres connection settings.
type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

// DSN returns the Postgres connection string for this config.
func (c DBConfig) DSN(tz string) string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		c.Host, c.Port, c.User, c.Password, c.Name, c.SSLMode, tz)
}

// URL returns the Postgres URL form used by golang-migrate.
func (c DBConfig) URL() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.User, c.Password, c.Host, c.Port, c.Name, c.SSLMode)
}

// StorageConfig holds S3-compatible object storage settings.
type StorageConfig struct {
	Endpoint     string // empty = AWS S3 default endpoint
	Region       string
	Bucket       string
	AccessKey    string
	SecretKey    string
	UsePathStyle bool
}

// NewConfig loads configuration. Real environment variables win over .env.
// The nearest .env in the working directory or any parent is used, because the
// API (and its tests) run from subfolders while .env lives at the repo root.
func NewConfig() (*Config, error) {
	if f := findUp(".env"); f != "" {
		if err := godotenv.Load(f); err != nil {
			return nil, fmt.Errorf("load %s: %w", f, err)
		}
	}
	return FromEnv(os.Getenv)
}

func findUp(name string) string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// FromEnv builds a Config from a lookup function (os.Getenv in production,
// a map in tests).
func FromEnv(get func(string) string) (*Config, error) {
	tz := withDefault(get("TZ"), "Asia/Bangkok")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, fmt.Errorf("invalid TZ %q: %w", tz, err)
	}
	httpPort, err := intOr(get("HTTP_PORT"), 8080)
	if err != nil {
		return nil, fmt.Errorf("invalid HTTP_PORT: %w", err)
	}
	dbPort, err := intOr(get("DB_PORT"), 5433)
	if err != nil {
		return nil, fmt.Errorf("invalid DB_PORT: %w", err)
	}
	appEnv := withDefault(get("APP_ENV"), "development")
	secret := get("JWT_SECRET")
	if secret == "" {
		if appEnv != "development" && appEnv != "test" {
			return nil, fmt.Errorf("JWT_SECRET is required when APP_ENV=%s", appEnv)
		}
		secret = "dev-only-insecure-jwt-secret-change-me"
	}
	if len(secret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}
	heartbeat := 25 * time.Second
	if v := get("SSE_HEARTBEAT"); v != "" {
		if heartbeat, err = time.ParseDuration(v); err != nil || heartbeat <= 0 {
			return nil, fmt.Errorf("invalid SSE_HEARTBEAT %q", v)
		}
	}
	wsHeartbeat := 20 * time.Second
	if v := get("WS_HEARTBEAT"); v != "" {
		if wsHeartbeat, err = time.ParseDuration(v); err != nil || wsHeartbeat <= 0 {
			return nil, fmt.Errorf("invalid WS_HEARTBEAT %q", v)
		}
	}
	return &Config{
		AppEnv:       appEnv,
		SSEHeartbeat: heartbeat,
		WSHeartbeat:  wsHeartbeat,
		JWTSecret:    []byte(secret),
		CookieSecure: appEnv != "development" && appEnv != "test",
		HTTPPort:     httpPort,
		Location:     loc,
		DocsEnabled:  get("API_DOCS") != "off",
		Mode:         get("MODE"),
		CORSOrigins:  splitList(get("CORS_ORIGINS")),
		DB: DBConfig{
			Host:     withDefault(get("DB_HOST"), "localhost"),
			Port:     dbPort,
			User:     withDefault(get("DB_USER"), "thc"),
			Password: get("DB_PASSWORD"),
			Name:     withDefault(get("DB_NAME"), "tiny_habit_club"),
			SSLMode:  withDefault(get("DB_SSLMODE"), "disable"),
		},
		Storage: StorageConfig{
			Endpoint:     get("STORAGE_ENDPOINT"),
			Region:       withDefault(get("STORAGE_REGION"), "ap-southeast-1"),
			Bucket:       get("STORAGE_BUCKET"),
			AccessKey:    get("STORAGE_ACCESS_KEY"),
			SecretKey:    get("STORAGE_SECRET_KEY"),
			UsePathStyle: get("STORAGE_USE_PATH_STYLE") == "true",
		},
	}, nil
}

func withDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func intOr(v string, def int) (int, error) {
	if v == "" {
		return def, nil
	}
	return strconv.Atoi(v)
}

func splitList(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
