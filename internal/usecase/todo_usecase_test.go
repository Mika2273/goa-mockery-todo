package usecase_test

import (
	"context"
	"errors"
	"testing"

	"example.com/goa-todo/internal/domain"
	"example.com/goa-todo/internal/mocks"
	"example.com/goa-todo/internal/usecase"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestTodoUsecase(t *testing.T) {
	ctx := context.Background()

	t.Run("Create_OK sets ID from repo.Save", func(t *testing.T) {
		repo := mocks.NewTodoRepository(t)

		// Save should mutate the passed *domain.Todo to simulate DB-assigned ID
		repo.EXPECT().
			Save(mock.Anything, mock.MatchedBy(func(t *domain.Todo) bool {
				return t.Title == "new task" && !t.Done
			})).
			Run(func(_ context.Context, td *domain.Todo) {
				td.ID = 123
			}).
			Return(nil)

		uc := usecase.NewTodoUsecase(repo)

		id, err := uc.Create(ctx, "new task")
		require.NoError(t, err)
		require.EqualValues(t, 123, id)
	})

	t.Run("Create_invalid_title returns error before hitting repo", func(t *testing.T) {
		repo := mocks.NewTodoRepository(t)
		uc := usecase.NewTodoUsecase(repo)

		// Assuming domain.NewTodo rejects empty title
		id, err := uc.Create(ctx, "")
		require.Error(t, err)
		require.Zero(t, id)
	})

	t.Run("Get_found", func(t *testing.T) {
		repo := mocks.NewTodoRepository(t)
		repo.EXPECT().
			FindByID(mock.Anything, int64(42)).
			Return(&domain.Todo{ID: 42, Title: "answer", Done: true}, nil)

		uc := usecase.NewTodoUsecase(repo)

		td, err := uc.Get(ctx, 42)
		require.NoError(t, err)
		require.Equal(t, int64(42), td.ID)
		require.True(t, td.Done)
	})

	t.Run("Get_error is propagated", func(t *testing.T) {
		repo := mocks.NewTodoRepository(t)
		repo.EXPECT().
			FindByID(mock.Anything, int64(99)).
			Return((*domain.Todo)(nil), errors.New("not found"))

		uc := usecase.NewTodoUsecase(repo)

		td, err := uc.Get(ctx, 99)
		require.Error(t, err)
		require.Nil(t, td)
	})

	t.Run("List_OK", func(t *testing.T) {
		repo := mocks.NewTodoRepository(t)
		repo.EXPECT().
			FindAll(mock.Anything).
			Return([]*domain.Todo{
				{ID: 1, Title: "a"},
				{ID: 2, Title: "b"},
			}, nil)

		uc := usecase.NewTodoUsecase(repo)

		out, err := uc.List(ctx)
		require.NoError(t, err)
		require.Len(t, out, 2)
	})

	t.Run("Rename_OK", func(t *testing.T) {
		repo := mocks.NewTodoRepository(t)
		repo.EXPECT().
			FindByID(mock.Anything, int64(7)).
			Return(&domain.Todo{ID: 7, Title: "old", Done: false}, nil)
		repo.EXPECT().
			Save(mock.Anything, mock.MatchedBy(func(td *domain.Todo) bool {
				return td.ID == 7 && td.Title == "new"
			})).
			Return(nil)

		uc := usecase.NewTodoUsecase(repo)

		err := uc.Rename(ctx, 7, "new")
		require.NoError(t, err)
	})

	t.Run("Rename_invalid_title returns error and does not Save", func(t *testing.T) {
		repo := mocks.NewTodoRepository(t)
		repo.EXPECT().
			FindByID(mock.Anything, int64(7)).
			Return(&domain.Todo{ID: 7, Title: "old", Done: false}, nil)

		uc := usecase.NewTodoUsecase(repo)

		err := uc.Rename(ctx, 7, "") // domain.Todo.Rename should reject empty title
		require.Error(t, err)
		// No Save expectation set; mock would fail if Save was called
	})

	t.Run("Complete_OK", func(t *testing.T) {
		repo := mocks.NewTodoRepository(t)
		repo.EXPECT().
			FindByID(mock.Anything, int64(5)).
			Return(&domain.Todo{ID: 5, Title: "do it", Done: false}, nil)
		repo.EXPECT().
			Save(mock.Anything, mock.MatchedBy(func(td *domain.Todo) bool {
				return td.ID == 5 && td.Done
			})).
			Return(nil)

		uc := usecase.NewTodoUsecase(repo)

		err := uc.Complete(ctx, 5)
		require.NoError(t, err)
	})

	t.Run("Delete_OK", func(t *testing.T) {
		repo := mocks.NewTodoRepository(t)
		repo.EXPECT().
			Delete(mock.Anything, int64(3)).
			Return(nil)

		uc := usecase.NewTodoUsecase(repo)

		err := uc.Delete(ctx, 3)
		require.NoError(t, err)
	})

	t.Run("Count_OK", func(t *testing.T) {
		repo := mocks.NewTodoRepository(t)
		repo.EXPECT().
			FindAll(mock.Anything).
			Return([]*domain.Todo{
				{ID: 1}, {ID: 2}, {ID: 3},
			}, nil)

		uc := usecase.NewTodoUsecase(repo)

		n, err := uc.Count(ctx)
		require.NoError(t, err)
		require.EqualValues(t, 3, n)
	})

	t.Run("Count_Error propagates", func(t *testing.T) {
		repo := mocks.NewTodoRepository(t)
		repo.EXPECT().
			FindAll(mock.Anything).
			Return(nil, errors.New("db down"))

		uc := usecase.NewTodoUsecase(repo)

		n, err := uc.Count(ctx)
		require.Error(t, err)
		require.Zero(t, n)
	})
}
