package postgresrepo

import (
	"context"
	"time"

	"example.com/goa-todo/internal/domain"
	"example.com/goa-todo/internal/repository"

	pgqueries "example.com/goa-todo/internal/infrastructure/db/postgres/gen"

	"github.com/jackc/pgx/v5/pgtype"
)

var _ repository.TodoRepository = (*PostgresTodoRepository)(nil)

type PostgresTodoRepository struct {
	q *pgqueries.Queries
}

// NewPostgresTodoRepository lets you inject any DBTX (pgx.Tx, pgxpool.Pool, etc.)
func NewPostgresTodoRepository(dbt pgqueries.DBTX) *PostgresTodoRepository {
	return &PostgresTodoRepository{q: pgqueries.New(dbt)}
}

// Save inserts or updates
func (r *PostgresTodoRepository) Save(ctx context.Context, t *domain.Todo) error {
	if t.ID == 0 {
		// Create new record
		created := pgtype.Timestamptz{}
		now := time.Now().UTC()
		created = pgtype.Timestamptz{Time: now, Valid: true}

		row, err := r.q.CreateTodo(ctx, pgqueries.CreateTodoParams{
			Title:     t.Title,
			Done:      t.Done,
			CreatedAt: created,
		})
		if err != nil {
			return err
		}

		// Map DB result to domain model
		t.ID = row.ID
		t.Title = row.Title
		t.Done = row.Done
		return nil
	}

	// Update existing record
	return r.q.UpdateTodo(ctx, pgqueries.UpdateTodoParams{
		ID:    t.ID,
		Title: t.Title,
		Done:  t.Done,
	})
}

func (r *PostgresTodoRepository) FindByID(ctx context.Context, id int64) (*domain.Todo, error) {
	row, err := r.q.GetTodo(ctx, id)
	if err != nil {
		return nil, err
	}
	return mapRowToDomain(row), nil
}

func (r *PostgresTodoRepository) FindAll(ctx context.Context) ([]*domain.Todo, error) {
	rows, err := r.q.ListTodos(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]*domain.Todo, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapRowToDomain(row))
	}
	return out, nil
}

func (r *PostgresTodoRepository) Delete(ctx context.Context, id int64) error {
	return r.q.DeleteTodo(ctx, id)
}

// --- helpers ---

func mapRowToDomain(row pgqueries.Todo) *domain.Todo {
	return &domain.Todo{
		ID:    row.ID,
		Title: row.Title,
		Done:  row.Done,
	}
}
