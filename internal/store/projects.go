package store

import (
	"context"
)

func (s *Store) CreateProject(ctx context.Context, userID int64, name string) (Project, error) {
	var p Project
	err := s.DB.QueryRow(ctx, `INSERT INTO projects (user_id,name) VALUES ($1,$2) RETURNING id,name,created_at,updated_at`, userID, name).Scan(&p.ID, &p.Name, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}
func (s *Store) ListProjects(ctx context.Context, userID, after int64, limit int) ([]Project, error) {
	rows, err := s.DB.Query(ctx, `SELECT id,name,created_at,updated_at FROM projects WHERE user_id=$1 AND id>$2 ORDER BY id LIMIT $3`, userID, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]Project, 0)
	for rows.Next() {
		var p Project
		if err = rows.Scan(&p.ID, &p.Name, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}
func (s *Store) GetProject(ctx context.Context, userID, id int64) (Project, error) {
	var p Project
	err := s.DB.QueryRow(ctx, `SELECT id,name,created_at,updated_at FROM projects WHERE user_id=$1 AND id=$2`, userID, id).Scan(&p.ID, &p.Name, &p.CreatedAt, &p.UpdatedAt)
	return p, mapError(err)
}
func (s *Store) UpdateProject(ctx context.Context, userID, id int64, name string) (Project, error) {
	var p Project
	err := s.DB.QueryRow(ctx, `UPDATE projects SET name=$3,updated_at=now() WHERE user_id=$1 AND id=$2 RETURNING id,name,created_at,updated_at`, userID, id, name).Scan(&p.ID, &p.Name, &p.CreatedAt, &p.UpdatedAt)
	return p, mapError(err)
}
func (s *Store) DeleteProject(ctx context.Context, userID, id int64) error {
	result, err := s.DB.Exec(ctx, `DELETE FROM projects WHERE user_id=$1 AND id=$2`, userID, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
