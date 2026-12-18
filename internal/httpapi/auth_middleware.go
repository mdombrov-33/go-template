package httpapi

import (
	"context"
	"encoding/base64"
	"errors"
	"example.com/go-template/internal/logging"
	"example.com/go-template/internal/store"
	"net/http"
	"strings"
)

type key int

const userKey key = 0
const tokenKey key = 1

func (a *API) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Authorization")
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || len(parts[1]) != 43 {
			w.Header().Set("WWW-Authenticate", `Bearer`)
			fail(w, 401, "authentication required")
			return
		}
		raw, err := base64.RawURLEncoding.DecodeString(parts[1])
		if err != nil || len(raw) != 32 {
			w.Header().Set("WWW-Authenticate", `Bearer`)
			fail(w, 401, "invalid token")
			return
		}
		u, err := a.db.UserByToken(r.Context(), parts[1])
		if errors.Is(err, store.ErrNotFound) {
			w.Header().Set("WWW-Authenticate", `Bearer`)
			fail(w, 401, "invalid token")
			return
		}
		if err != nil {
			a.internalError(w, r, err)
			return
		}
		if s := state(r); s != nil {
			s.userID = u.ID
		}
		ctx := logging.WithContext(r.Context(), logging.FromContext(r.Context(), a.log).With("user_id", u.ID))
		ctx = context.WithValue(ctx, userKey, u)
		ctx = context.WithValue(ctx, tokenKey, parts[1])
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
func user(r *http.Request) store.User { return r.Context().Value(userKey).(store.User) }
