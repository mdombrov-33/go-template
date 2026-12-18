# Go API template

PostgreSQL-backed REST API with opaque bearer tokens and an example user-owned resource. Change the module path in `go.mod` and imports before publishing.

## Start

Requires Go, Docker Compose, and the `goose` CLI. The sample database credentials are for local development only.

```sh
cp .env.example .env
make db-up
make migrate-up
make run
```

- `cmd/api` — configuration, startup and shutdown
- `internal/config` — environment validation
- `internal/httpapi` — HTTP routes, authentication, project handlers and middleware
- `internal/logging` — structured logger configuration and redaction
- `internal/build` — version metadata for logs
- `internal/store` — PostgreSQL queries and connection pool
- `migrations` — versioned SQL migrations
- `GET /health/live`, `GET /health/ready` — health checks
- `POST /v1/users`, `POST /v1/tokens`, `GET /v1/me`, `DELETE /v1/tokens/current` — accounts and sessions
- `/v1/projects` — authenticated example CRUD; list accepts `limit` and `after` cursor

The `make run` and migration commands load `.env` automatically. An explicitly exported `DATABASE_URL` takes precedence.

Use `make migrate-status` to inspect migrations and `make migrate-down` to roll back the last migration. Goose tracks its own migration history; databases previously migrated with another tool need their history reconciled before switching.

Run `make fmt` to format and `make check` to verify. `LOG_LEVEL` accepts `debug`, `info`, or `error`; development logs are colored on terminals (set `NO_COLOR=1` to disable colors), and other environments emit JSON to stderr. Supply build metadata with `-ldflags "-X example.com/go-template/internal/build.Version=... -X example.com/go-template/internal/build.GitSHA=..."` (or Docker build arguments `VERSION` and `GIT_SHA`). Request logs include a route template and request ID; error details are deliberately limited to avoid leaking user data.

Run `make check`. For database integration tests, apply migrations to a **dedicated test database**, then set `TEST_DATABASE_URL` and run `make test-integration`. Tests delete their own test users and projects.

Before production: provision TLS, secrets, backups, monitoring and centralized rate limiting at your ingress; restrict database access and apply migrations as a separate deployment step. Registration is open and does not verify email; add verification, password recovery, account policy and abuse controls for your product. Remove expired token rows periodically (`DELETE FROM auth_tokens WHERE expires_at < now()`). CORS is disabled unless explicit origins are configured. Tune database pool size across all replicas. Do not use the Compose database credentials in production.

Observability: `GET /metrics` listens on `DIAGNOSTICS_ADDR` (loopback only, default `127.0.0.1:9090`). Set `ENABLE_PPROF=true` to enable `/debug/pprof/` outside production. Set `ENABLE_TRACING=true` and `OTEL_EXPORTER_OTLP_ENDPOINT` to export OTLP/HTTP traces; configure collector access and sampling for your deployment. Use `logging.FromContext` for request-scoped logs and `observability.HTTPClient` for outbound request ID and trace propagation. `monitoring/alerts.yml` contains example Prometheus rules; host rules require node-exporter. Configure scraping, alert routing, thresholds and a collector in your environment.
