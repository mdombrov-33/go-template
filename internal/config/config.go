package config

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr, DatabaseURL, Environment string
	LogLevel                       string
	DiagnosticsAddr                string
	Profiling, Tracing             bool
	DBMaxConns                     int32
	AllowedOrigins                 []string
	TokenTTL, ShutdownTimeout      time.Duration
}

func Load() (Config, error) {
	c := Config{Addr: env("HTTP_ADDR", ":8080"), DatabaseURL: os.Getenv("DATABASE_URL"), Environment: env("APP_ENV", "development")}
	c.DiagnosticsAddr = env("DIAGNOSTICS_ADDR", "127.0.0.1:9090")
	host, _, addrErr := net.SplitHostPort(c.DiagnosticsAddr)
	ip := net.ParseIP(host)
	if addrErr != nil || ip == nil || !ip.IsLoopback() {
		return c, errors.New("DIAGNOSTICS_ADDR must use a loopback IP address and port")
	}
	var parseErr error
	c.Profiling, parseErr = strconv.ParseBool(env("ENABLE_PPROF", "false"))
	if parseErr != nil {
		return c, errors.New("ENABLE_PPROF must be a boolean")
	}
	c.Tracing, parseErr = strconv.ParseBool(env("ENABLE_TRACING", "false"))
	if parseErr != nil {
		return c, errors.New("ENABLE_TRACING must be a boolean")
	}
	c.LogLevel = env("LOG_LEVEL", "info")
	if c.LogLevel != "debug" && c.LogLevel != "info" && c.LogLevel != "error" {
		return c, errors.New("LOG_LEVEL must be debug, info, or error")
	}
	var err error
	n, err := strconv.ParseInt(env("DB_MAX_CONNS", "10"), 10, 32)
	if err != nil || n < 1 {
		return c, errors.New("DB_MAX_CONNS must be a positive integer")
	}
	c.DBMaxConns = int32(n)
	c.TokenTTL, err = time.ParseDuration(env("TOKEN_TTL", "24h"))
	if err != nil || c.TokenTTL <= 0 {
		return c, errors.New("TOKEN_TTL must be a positive duration")
	}
	c.ShutdownTimeout, err = time.ParseDuration(env("SHUTDOWN_TIMEOUT", "10s"))
	if err != nil || c.ShutdownTimeout <= 0 {
		return c, errors.New("SHUTDOWN_TIMEOUT must be a positive duration")
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	if c.Environment != "development" && c.Environment != "test" && c.Environment != "production" {
		return c, errors.New("APP_ENV must be development, test, or production")
	}
	if c.Environment == "production" && c.Profiling {
		return c, errors.New("ENABLE_PPROF is not allowed in production")
	}
	for _, raw := range strings.Split(os.Getenv("CORS_ORIGINS"), ",") {
		if raw = strings.TrimSpace(raw); raw != "" {
			u, e := url.Parse(raw)
			if e != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
				return c, errors.New("invalid CORS_ORIGINS entry")
			}
			c.AllowedOrigins = append(c.AllowedOrigins, raw)
		}
	}
	return c, nil
}
func env(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
