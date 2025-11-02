package cron_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"example.com/goa-todo/internal/domain"
	"example.com/goa-todo/internal/interface/cron"
	"example.com/goa-todo/internal/mocks"
	"example.com/goa-todo/internal/usecase"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestTodoCron_Run_OK(t *testing.T) {
	repo := mocks.NewTodoRepository(t)

	// Cron -> usecase.Create -> repo.Save(*Todo).
	// We only check the generated title prefix, not the exact timestamp.
	repo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(td *domain.Todo) bool {
			return strings.HasPrefix(td.Title, "auto: ")
		})).
		// Simulate DB assigning an ID (not strictly needed, but realistic)
		Run(func(_ context.Context, td *domain.Todo) { td.ID = 777 }).
		Return(nil)

	uc := usecase.NewTodoUsecase(repo)

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))

	job := cron.NewTodoCron(uc, logger)
	job.Run()

	logs := buf.String()
	require.Contains(t, logs, "level=INFO")
	require.Contains(t, logs, "created todo from cron")
	require.Contains(t, logs, "title=") // contains the generated title
}

func TestTodoCron_Run_Error(t *testing.T) {
	repo := mocks.NewTodoRepository(t)

	repo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(td *domain.Todo) bool {
			return strings.HasPrefix(td.Title, "auto: ")
		})).
		Return(errors.New("db down"))

	uc := usecase.NewTodoUsecase(repo)

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))

	job := cron.NewTodoCron(uc, logger)
	job.Run()

	logs := buf.String()
	require.Contains(t, logs, "level=ERROR")
	require.Contains(t, logs, "failed to create todo from cron")
	// Ensure we didn't log the success message
	require.NotContains(t, logs, "created todo from cron")
}
