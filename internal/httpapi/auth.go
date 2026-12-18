package httpapi

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"example.com/go-template/internal/store"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"net/mail"
	"strings"
	"time"
)

func validEmail(raw string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	address, err := mail.ParseAddress(s)
	return s, err == nil && address.Address == s && len(s) <= 254 && !strings.ContainsAny(s, "\r\n")
}
func (a *API) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if decode(w, r, &in) != nil {
		fail(w, 400, "invalid JSON body")
		return
	}
	email, ok := validEmail(in.Email)
	if !ok || len(in.Password) < 12 || len(in.Password) > 72 {
		fail(w, 400, "provide a valid email and a password of 12 to 72 bytes")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	u, err := a.db.CreateUser(r.Context(), email, string(hash))
	if errors.Is(err, store.ErrConflict) {
		fail(w, 409, "email already registered")
		return
	}
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	write(w, 201, map[string]any{"user": u})
}

var dummyHash = []byte("$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy")

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if decode(w, r, &in) != nil {
		fail(w, 400, "invalid JSON body")
		return
	}
	email, ok := validEmail(in.Email)
	if !ok || len(in.Password) > 72 {
		fail(w, 401, "invalid credentials")
		return
	}
	u, err := a.db.UserByEmail(r.Context(), email)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		a.internalError(w, r, err)
		return
	}
	hash := []byte(u.PasswordHash)
	if errors.Is(err, store.ErrNotFound) {
		hash = dummyHash
	}
	valid := bcrypt.CompareHashAndPassword(hash, []byte(in.Password)) == nil
	if !valid || err != nil {
		fail(w, 401, "invalid credentials")
		return
	}
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		a.internalError(w, r, err)
		return
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	expires := time.Now().UTC().Add(a.tokenTTL)
	if err = a.db.CreateToken(r.Context(), u.ID, token, expires); err != nil {
		a.internalError(w, r, err)
		return
	}
	write(w, 201, map[string]any{"token": token, "expires_at": expires})
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	write(w, 200, map[string]any{"user": user(r)})
}
func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	if err := a.db.DeleteToken(r.Context(), r.Context().Value(tokenKey).(string)); err != nil {
		a.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
