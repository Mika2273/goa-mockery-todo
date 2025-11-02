package http_test

import (
	"context"
	"errors"
	"testing"

	todogen "example.com/goa-todo/gen/todos"
	"example.com/goa-todo/internal/domain"
	httph "example.com/goa-todo/internal/interface/http"
	"example.com/goa-todo/internal/mocks"
	"example.com/goa-todo/internal/usecase"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestList_OK(t *testing.T) {
	ctx := context.Background()
	repo := mocks.NewTodoRepository(t)

	// Arrange repository behavior for usecase.List
	inputTodos := []*domain.Todo{
		{ID: 1, Title: "buy milk", Done: false},
		{ID: 2, Title: "walk dog", Done: true},
	}
	repo.EXPECT().
		FindAll(mock.Anything).
		Return(inputTodos, nil)

	uc := usecase.NewTodoUsecase(repo) // adapt if your ctor differs
	h := httph.NewTodoService(uc)

	// Act
	out, err := h.List(ctx)

	// Assert
	require.NoError(t, err)
	require.Len(t, out, 2)
	require.Equal(t, todogen.TodoCollection{
		&todogen.Todo{ID: 1, Title: "buy milk", Done: false},
		&todogen.Todo{ID: 2, Title: "walk dog", Done: true},
	}, out)
}

func TestGet_Found(t *testing.T) {
	ctx := context.Background()
	repo := mocks.NewTodoRepository(t)

	repo.EXPECT().
		FindByID(mock.Anything, int64(42)).
		Return(&domain.Todo{ID: 42, Title: "answer", Done: true}, nil)

	uc := usecase.NewTodoUsecase(repo)
	h := httph.NewTodoService(uc)

	res, err := h.Get(ctx, &todogen.GetPayload{ID: 42})
	require.NoError(t, err)
	require.Equal(t, &todogen.Todo{ID: 42, Title: "answer", Done: true}, res)
}

func TestGet_NotFound_isWrapped(t *testing.T) {
	ctx := context.Background()
	repo := mocks.NewTodoRepository(t)

	repo.EXPECT().
		FindByID(mock.Anything, int64(999)).
		Return((*domain.Todo)(nil), errors.New("no rows in result set"))

	uc := usecase.NewTodoUsecase(repo)
	h := httph.NewTodoService(uc)

	res, err := h.Get(ctx, &todogen.GetPayload{ID: 999})
	require.Nil(t, res)
	require.Error(t, err)
}

func TestCreate_OK(t *testing.T) {
	ctx := context.Background()
	repo := mocks.NewTodoRepository(t)

	repo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(t *domain.Todo) bool {
			return t.Title == "new task" && !t.Done
		})).
		Run(func(_ context.Context, t *domain.Todo) {
			t.ID = 123 // simulate DB-assigned ID
		}).
		Return(nil)

	uc := usecase.NewTodoUsecase(repo)
	h := httph.NewTodoService(uc)

	out, err := h.Create(ctx, &todogen.TodoPayload{Title: "new task"})
	require.NoError(t, err)
	require.NotNil(t, out)
	require.EqualValues(t, 123, out.ID) // now deterministic
}

func TestRename_OK(t *testing.T) {
	ctx := context.Background()
	repo := mocks.NewTodoRepository(t)

	// Typical flow: Get -> mutate -> Save
	repo.EXPECT().
		FindByID(mock.Anything, int64(7)).
		Return(&domain.Todo{ID: 7, Title: "old", Done: false}, nil)
	repo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(t *domain.Todo) bool {
			return t.ID == 7 && t.Title == "new"
		})).
		Return(nil)

	uc := usecase.NewTodoUsecase(repo)
	h := httph.NewTodoService(uc)

	err := h.Rename(ctx, &todogen.RenamePayload{ID: 7, Title: "new"})
	require.NoError(t, err)
}

func TestComplete_OK(t *testing.T) {
	ctx := context.Background()
	repo := mocks.NewTodoRepository(t)

	repo.EXPECT().
		FindByID(mock.Anything, int64(5)).
		Return(&domain.Todo{ID: 5, Title: "do it", Done: false}, nil)
	repo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(t *domain.Todo) bool {
			return t.ID == 5 && t.Done
		})).
		Return(nil)

	uc := usecase.NewTodoUsecase(repo)
	h := httph.NewTodoService(uc)

	err := h.Complete(ctx, &todogen.CompletePayload{ID: 5})
	require.NoError(t, err)
}

func TestDelete_OK(t *testing.T) {
	ctx := context.Background()
	repo := mocks.NewTodoRepository(t)

	repo.EXPECT().
		Delete(mock.Anything, int64(3)).
		Return(nil)

	uc := usecase.NewTodoUsecase(repo)
	h := httph.NewTodoService(uc)

	err := h.Delete(ctx, &todogen.DeletePayload{ID: 3})
	require.NoError(t, err)
}
