package usecase

import (
	"context"

	"example.com/goa-todo/internal/domain"
	"example.com/goa-todo/internal/repository"
)

type TodoUsecase struct {
	repo repository.TodoRepository
}

func NewTodoUsecase(r repository.TodoRepository) *TodoUsecase {
	return &TodoUsecase{repo: r}
}

func (u *TodoUsecase) Create(ctx context.Context, title string) (int64, error) {
	t, err := domain.NewTodo(title)
	if err != nil {
		return 0, err
	}
	if err := u.repo.Save(ctx, t); err != nil {
		return 0, err
	}
	return t.ID, nil
}

func (u *TodoUsecase) Get(ctx context.Context, id int64) (*domain.Todo, error) {
	return u.repo.FindByID(ctx, id)
}

func (u *TodoUsecase) List(ctx context.Context) ([]*domain.Todo, error) {
	return u.repo.FindAll(ctx)
}

func (u *TodoUsecase) Rename(ctx context.Context, id int64, title string) error {
	t, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if err := t.Rename(title); err != nil {
		return err
	}
	return u.repo.Save(ctx, t)
}

func (u *TodoUsecase) Complete(ctx context.Context, id int64) error {
	t, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	t.Complete()
	return u.repo.Save(ctx, t)
}

func (u *TodoUsecase) Delete(ctx context.Context, id int64) error {
	return u.repo.Delete(ctx, id)
}

func (u *TodoUsecase) Count(ctx context.Context) (int64, error) {
	items, err := u.repo.FindAll(ctx)
	if err != nil {
		return 0, err
	}
	return int64(len(items)), nil
}
