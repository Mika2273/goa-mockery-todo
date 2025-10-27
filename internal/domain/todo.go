package domain

import (
	"errors"
	"github.com/google/uuid"
)

var (
	ErrInvalidTitle = errors.New("invalid title")
)

type Todo struct {
	ID    string
	Title string
	Done  bool
}

func NewTodo(title string) (*Todo, error) {
	if !validTitle(title) {
		return nil, ErrInvalidTitle
	}
	return &Todo{
		ID:    uuid.NewString(),
		Title: title,
		Done:  false,
	}, nil
}

func (t *Todo) Rename(title string) error {
	if !validTitle(title) {
		return ErrInvalidTitle
	}
	t.Title = title
	return nil
}

func (t *Todo) Complete() { t.Done = true }

func validTitle(s string) bool {
	if len(s) == 0 || len(s) > 100 {
		return false
	}
	return true
}
