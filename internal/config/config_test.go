package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("CORS_ORIGINS", "https://example.com,http://localhost:3000")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(c.AllowedOrigins) != 2 || c.DBMaxConns != 10 {
		t.Fatalf("unexpected config: %+v", c)
	}
	t.Setenv("CORS_ORIGINS", "*")
	if _, err = Load(); err == nil {
		t.Fatal("expected invalid origin")
	}
	t.Setenv("CORS_ORIGINS", "")
	t.Setenv("DB_MAX_CONNS", "0")
	if _, err = Load(); err == nil {
		t.Fatal("expected invalid pool size")
	}
}

func TestInvalidLogLevel(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("LOG_LEVEL", "warn")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid LOG_LEVEL")
	}
}

func TestDiagnosticsSafety(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("DIAGNOSTICS_ADDR", "0.0.0.0:9090")
	if _, err := Load(); err == nil {
		t.Fatal("expected public diagnostics to be rejected")
	}
	t.Setenv("DIAGNOSTICS_ADDR", "127.0.0.1:9090")
	t.Setenv("APP_ENV", "production")
	t.Setenv("ENABLE_PPROF", "true")
	if _, err := Load(); err == nil {
		t.Fatal("expected production profiling to be rejected")
	}
}
