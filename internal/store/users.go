package store

import (
	"context"
	"crypto/sha256"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"time"
)

func (s *Store) CreateUser(ctx context.Context, email, hash string) (User, error) {
	var u User
	err := s.DB.QueryRow(ctx, `INSERT INTO users (email,password_hash) VALUES ($1,$2) RETURNING id,email,created_at`, email, hash).Scan(&u.ID, &u.Email, &u.CreatedAt)
	var pgerr *pgconn.PgError
	if errors.As(err, &pgerr) && pgerr.Code == "23505" {
		return u, ErrConflict
	}
	return u, err
}
func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := s.DB.QueryRow(ctx, `SELECT id,email,password_hash,created_at FROM users WHERE email=$1`, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt)
	return u, mapError(err)
}
func (s *Store) CreateToken(ctx context.Context, userID int64, token string, expires time.Time) error {
	hash := sha256.Sum256([]byte(token))
	_, err := s.DB.Exec(ctx, `INSERT INTO auth_tokens (hash,user_id,expires_at) VALUES ($1,$2,$3)`, hash[:], userID, expires)
	return err
}
func (s *Store) UserByToken(ctx context.Context, token string) (User, error) {
	hash := sha256.Sum256([]byte(token))
	var u User
	err := s.DB.QueryRow(ctx, `SELECT u.id,u.email,u.created_at FROM users u JOIN auth_tokens t ON t.user_id=u.id WHERE t.hash=$1 AND t.expires_at > now()`, hash[:]).Scan(&u.ID, &u.Email, &u.CreatedAt)
	return u, mapError(err)
}
func (s *Store) DeleteToken(ctx context.Context, token string) error {
	hash := sha256.Sum256([]byte(token))
	_, err := s.DB.Exec(ctx, `DELETE FROM auth_tokens WHERE hash=$1`, hash[:])
	return err
}
