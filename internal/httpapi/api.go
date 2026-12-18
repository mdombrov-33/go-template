package httpapi

import (
	"example.com/go-template/internal/observability"
	"github.com/go-chi/chi/v5"
	"log/slog"
	"net/http"
	"time"
)

type API struct {
	db       Repository
	log      *slog.Logger
	tokenTTL time.Duration
	origins  map[string]bool
	metrics  *observability.Metrics
}

func New(db Repository, log *slog.Logger, tokenTTL time.Duration, origins []string, metrics ...*observability.Metrics) http.Handler {
	a := &API{db: db, log: log, tokenTTL: tokenTTL, origins: make(map[string]bool)}
	if len(metrics) > 0 {
		a.metrics = metrics[0]
	}
	for _, o := range origins {
		a.origins[o] = true
	}
	r := chi.NewRouter()
	r.Use(a.middleware)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { fail(w, http.StatusNotFound, "not found") })
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		fail(w, http.StatusMethodNotAllowed, "method not allowed")
	})
	r.Get("/health/live", func(w http.ResponseWriter, r *http.Request) {
		write(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/health/ready", a.ready)
	r.Route("/v1", func(r chi.Router) {
		r.Post("/users", a.register)
		r.Post("/tokens", a.login)
		r.Group(func(r chi.Router) {
			r.Use(a.authenticate)
			r.Get("/me", a.me)
			r.Delete("/tokens/current", a.logout)
			r.Get("/projects", a.listProjects)
			r.Post("/projects", a.createProject)
			r.Get("/projects/{id}", a.getProject)
			r.Put("/projects/{id}", a.updateProject)
			r.Delete("/projects/{id}", a.deleteProject)
		})
	})
	return r
}
