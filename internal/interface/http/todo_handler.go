package http

import (
	"context"
	"errors"
	todogen "example.com/goa-todo/gen/todos"
	"example.com/goa-todo/internal/usecase"
)

type TodoHandler struct {
	uc *usecase.TodoUsecase
}

func NewTodoService(uc *usecase.TodoUsecase) *TodoHandler { return &TodoHandler{uc: uc} }

func (h *TodoHandler) List(ctx context.Context) (res todogen.TodoCollection, err error) {
	items, err := h.uc.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make(todogen.TodoCollection, 0, len(items))
	for _, t := range items {
		out = append(out, &todogen.Todo{ID: t.ID, Title: t.Title, Done: t.Done})
	}
	return out, nil
}

func (h *TodoHandler) Get(ctx context.Context, p *todogen.GetPayload) (res *todogen.Todo, err error) {
	t, err := h.uc.Get(ctx, p.ID)
	if err != nil {
		return nil, todogen.MakeNotFound(errors.New("not found"))
	}
	return &todogen.Todo{ID: t.ID, Title: t.Title, Done: t.Done}, nil
}

func (h *TodoHandler) Create(ctx context.Context, p *todogen.TodoPayload) (res *todogen.CreateResult, err error) {
	id, err := h.uc.Create(ctx, p.Title)
	if err != nil {
		return nil, err
	}
	return &todogen.CreateResult{ID: id}, nil
}

func (h *TodoHandler) Rename(ctx context.Context, p *todogen.RenamePayload) (err error) {
	return h.uc.Rename(ctx, p.ID, p.Title)
}

func (h *TodoHandler) Complete(ctx context.Context, p *todogen.CompletePayload) (err error) {
	return h.uc.Complete(ctx, p.ID)
}

func (h *TodoHandler) Delete(ctx context.Context, p *todogen.DeletePayload) (err error) {
	return h.uc.Delete(ctx, p.ID)
}
