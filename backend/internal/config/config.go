package config

import (
	"net"
	"net/url"
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseURL string
	RedisURL    string
	JWTSecret   string
	Port        string
	CORSOrigin  string
	PupilJWTExp time.Duration
	StaffJWTExp time.Duration
}

func Load() Config {
	return Config{
		DatabaseURL: databaseURL(),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:   getEnv("JWT_SECRET", "dev-jwt-secret-change-in-production-min-32-chars"),
		Port:        getEnv("PORT", "8080"),
		CORSOrigin:  getEnv("CORS_ORIGIN", "http://localhost:5173"),
		PupilJWTExp: 8 * time.Hour,
		StaffJWTExp: 2 * time.Hour,
	}
}

// databaseURL prefers discrete POSTGRES_* vars (K8s) so passwords are URL-encoded correctly.
func databaseURL() string {
	if host := os.Getenv("POSTGRES_HOST"); host != "" {
		user := getEnv("POSTGRES_USER", "maths")
		pass := os.Getenv("POSTGRES_PASSWORD")
		db := getEnv("POSTGRES_DB", "maths_lms")
		port := getEnv("POSTGRES_PORT", "5432")
		u := url.URL{
			Scheme: "postgres",
			User:   url.UserPassword(user, pass),
			Host:   net.JoinHostPort(host, port),
			Path:   "/" + db,
		}
		q := u.Query()
		q.Set("sslmode", "disable")
		u.RawQuery = q.Encode()
		return u.String()
	}
	return getEnv("DATABASE_URL", "postgres://maths:maths_dev_password@localhost:5432/maths_lms?sslmode=disable")
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

// ConnStringForLog returns a redacted DSN for error messages.
func ConnStringForLog(cfg Config) string {
	u, err := url.Parse(cfg.DatabaseURL)
	if err != nil {
		return "(invalid database url)"
	}
	if u.User != nil {
		u.User = url.UserPassword(u.User.Username(), "****")
	}
	return u.String()
}

func ExampleConnString(host, user, password, db string) string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, password),
		Host:   net.JoinHostPort(host, "5432"),
		Path:   "/" + db,
	}
	q := u.Query()
	q.Set("sslmode", "disable")
	u.RawQuery = q.Encode()
	return u.String()
}
