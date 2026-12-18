package httpapi

import (
	"context"
	"example.com/go-template/internal/store"
	"time"
)

type Repository interface {
	Ping(context.Context) error
	CreateUser(context.Context, string, string) (store.User, error)
	UserByEmail(context.Context, string) (store.User, error)
	CreateToken(context.Context, int64, string, time.Time) error
	UserByToken(context.Context, string) (store.User, error)
	DeleteToken(context.Context, string) error
	CreateProject(context.Context, int64, string) (store.Project, error)
	ListProjects(context.Context, int64, int64, int) ([]store.Project, error)
	GetProject(context.Context, int64, int64) (store.Project, error)
	UpdateProject(context.Context, int64, int64, string) (store.Project, error)
	DeleteProject(context.Context, int64, int64) error
}
