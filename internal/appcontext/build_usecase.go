package appcontext

import (
	"context"
	"fmt"
	"os"

	"example.com/goa-todo/internal/infrastructure/db/postgres"
	"example.com/goa-todo/internal/usecase"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CloseFunc func()

func BuildUsecase(ctx context.Context) (*usecase.TodoUsecase, CloseFunc, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, nil, fmt.Errorf("DATABASE_URL is not set")
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("pgxpool.New: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("db ping failed: %w", err)
	}

	repo := postgresrepo.NewPostgresTodoRepository(pool)
	uc := usecase.NewTodoUsecase(repo)

	cleanup := func() { pool.Close() }
	return uc, cleanup, nil
}
