package httpapi

import (
	"errors"
	"example.com/go-template/internal/store"
	"fmt"
	"github.com/go-chi/chi/v5"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

func projectID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}
func projectName(w http.ResponseWriter, r *http.Request) (string, bool) {
	var in struct {
		Name string `json:"name"`
	}
	if decode(w, r, &in) != nil {
		fail(w, 400, "invalid JSON body")
		return "", false
	}
	name := strings.TrimSpace(in.Name)
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 200 {
		fail(w, 400, "name must contain 1 to 200 characters")
		return "", false
	}
	return name, true
}
func (a *API) projectError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, store.ErrNotFound) {
		fail(w, 404, "not found")
		return
	}
	a.internalError(w, r, err)
}
func (a *API) createProject(w http.ResponseWriter, r *http.Request) {
	name, ok := projectName(w, r)
	if !ok {
		return
	}
	p, err := a.db.CreateProject(r.Context(), user(r).ID, name)
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/v1/projects/%d", p.ID))
	write(w, 201, map[string]any{"project": p})
}
func (a *API) listProjects(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	after := int64(0)
	limit := 20
	var err error
	if q.Has("after") {
		after, err = strconv.ParseInt(q.Get("after"), 10, 64)
		if err != nil || after < 0 {
			fail(w, 400, "invalid after cursor")
			return
		}
	}
	if q.Has("limit") {
		limit, err = strconv.Atoi(q.Get("limit"))
		if err != nil || limit < 1 || limit > 100 {
			fail(w, 400, "limit must be between 1 and 100")
			return
		}
	}
	ps, err := a.db.ListProjects(r.Context(), user(r).ID, after, limit+1)
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	var next any
	if len(ps) > limit {
		ps = ps[:limit]
		next = ps[len(ps)-1].ID
	}
	write(w, 200, map[string]any{"projects": ps, "next_cursor": next})
}
func (a *API) getProject(w http.ResponseWriter, r *http.Request) {
	id, err := projectID(r)
	if err != nil {
		fail(w, 400, "invalid id")
		return
	}
	p, err := a.db.GetProject(r.Context(), user(r).ID, id)
	if err != nil {
		a.projectError(w, r, err)
		return
	}
	write(w, 200, map[string]any{"project": p})
}
func (a *API) updateProject(w http.ResponseWriter, r *http.Request) {
	id, err := projectID(r)
	if err != nil {
		fail(w, 400, "invalid id")
		return
	}
	name, ok := projectName(w, r)
	if !ok {
		return
	}
	p, err := a.db.UpdateProject(r.Context(), user(r).ID, id, name)
	if err != nil {
		a.projectError(w, r, err)
		return
	}
	write(w, 200, map[string]any{"project": p})
}
func (a *API) deleteProject(w http.ResponseWriter, r *http.Request) {
	id, err := projectID(r)
	if err != nil {
		fail(w, 400, "invalid id")
		return
	}
	if err = a.db.DeleteProject(r.Context(), user(r).ID, id); err != nil {
		a.projectError(w, r, err)
		return
	}
	w.WriteHeader(204)
}
