package repository

import (
	"context"
	"example.com/goa-todo/internal/domain"
)

type TodoRepository interface {
	Save(ctx context.Context, todo *domain.Todo) error
	FindByID(ctx context.Context, id int64) (*domain.Todo, error)
	FindAll(ctx context.Context) ([]*domain.Todo, error)
	Delete(ctx context.Context, id int64) error
}
