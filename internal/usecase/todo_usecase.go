package usecase

import (
	"example.com/goa-todo/internal/domain"
	"example.com/goa-todo/internal/repository"
)

type TodoUsecase struct {
	repo repository.TodoRepository
}

func NewTodoUsecase(r repository.TodoRepository) *TodoUsecase {
	return &TodoUsecase{repo: r}
}

func (u *TodoUsecase) Create(title string) (string, error) {
	t, err := domain.NewTodo(title)
	if err != nil {
		return "", err
	}
	if err := u.repo.Save(t); err != nil {
		return "", err
	}
	return t.ID, nil
}

func (u *TodoUsecase) Get(id string) (*domain.Todo, error) {
	return u.repo.FindByID(id)
}

func (u *TodoUsecase) List() ([]*domain.Todo, error) {
	return u.repo.FindAll()
}

func (u *TodoUsecase) Rename(id, title string) error {
	t, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}
	if err := t.Rename(title); err != nil {
		return err
	}
	return u.repo.Save(t)
}

func (u *TodoUsecase) Complete(id string) error {
	t, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}
	t.Complete()
	return u.repo.Save(t)
}

func (u *TodoUsecase) Delete(id string) error {
	return u.repo.Delete(id)
}
