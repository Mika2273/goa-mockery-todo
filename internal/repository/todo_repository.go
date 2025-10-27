package repository

import "example.com/goa-todo/internal/domain"

type TodoRepository interface {
	Save(*domain.Todo) error
	FindByID(id string) (*domain.Todo, error)
	FindAll() ([]*domain.Todo, error)
	Delete(id string) error
}
