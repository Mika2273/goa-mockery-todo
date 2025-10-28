package mssql

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	_ "github.com/denisenkom/go-mssqldb"

	"example.com/goa-todo/internal/domain"
	"example.com/goa-todo/internal/repository"
)

var _ repository.TodoRepository = (*TodoRepo)(nil)

// TodoRepo stores the whole domain.Todo as JSON in SQL Server.
// This avoids tight coupling to column layout and lets you evolve the struct freely.
type TodoRepo struct {
	db        *sql.DB
	tableName string
}

// NewTodoRepo creates a repo and (optionally) ensures the table exists.
func NewTodoRepo(db *sql.DB, tableName string) *TodoRepo {
	if tableName == "" {
		tableName = "todos"
	}
	return &TodoRepo{db: db, tableName: tableName}
}

// EnsureSchema creates the table if it doesn't exist. Call once at startup.
func (r *TodoRepo) EnsureSchema(ctx context.Context) error {
	ddl := fmt.Sprintf(`
IF NOT EXISTS (SELECT 1 FROM sys.tables WHERE name = N'%s')
BEGIN
  CREATE TABLE [%s] (
    [id] NVARCHAR(128) NOT NULL PRIMARY KEY,
    [doc] NVARCHAR(MAX) NOT NULL,           -- JSON blob of domain.Todo
    [created_at] DATETIME2 NOT NULL CONSTRAINT DF_%s_created DEFAULT SYSUTCDATETIME(),
    [updated_at] DATETIME2 NOT NULL CONSTRAINT DF_%s_updated DEFAULT SYSUTCDATETIME()
  );
  -- Optional: validate JSON on insert/update (SQL Server supports JSON functions)
  -- You can add a CHECK constraint if you like:
  -- ALTER TABLE [%s]  WITH CHECK ADD CONSTRAINT CK_%s_doc_json CHECK (ISJSON([doc]) = 1);
END
`, r.tableName, r.tableName, r.tableName, r.tableName, r.tableName, r.tableName)

	_, err := r.db.ExecContext(ctx, ddl)
	return err
}

func (r *TodoRepo) Save(t *domain.Todo) error {
	// Upsert by id using MERGE to avoid race conditions.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	js, err := json.Marshal(t)
	if err != nil {
		return fmt.Errorf("marshal todo: %w", err)
	}

	q := fmt.Sprintf(`
MERGE [%s] WITH (HOLDLOCK) AS target
USING (SELECT @id AS id, @doc AS doc) AS src
ON target.id = src.id
WHEN MATCHED THEN
  UPDATE SET doc = src.doc, updated_at = SYSUTCDATETIME()
WHEN NOT MATCHED THEN
  INSERT (id, doc) VALUES (src.id, src.doc);
`, r.tableName)

	// Use named parameters for go-mssqldb.
	_, err = r.db.ExecContext(
		ctx,
		q,
		sql.Named("id", t.ID),
		sql.Named("doc", string(js)),
	)
	return err
}

func (r *TodoRepo) FindByID(id string) (*domain.Todo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	q := fmt.Sprintf(`SELECT [doc] FROM [%s] WHERE [id] = @id`, r.tableName)

	var doc string
	err := r.db.QueryRowContext(ctx, q, sql.Named("id", id)).Scan(&doc)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("not found")
		}
		return nil, err
	}

	var out domain.Todo
	if err := json.Unmarshal([]byte(doc), &out); err != nil {
		return nil, fmt.Errorf("unmarshal todo: %w", err)
	}
	return &out, nil
}

func (r *TodoRepo) FindAll() ([]*domain.Todo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	q := fmt.Sprintf(`SELECT [doc] FROM [%s] ORDER BY [created_at] ASC`, r.tableName)

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*domain.Todo
	for rows.Next() {
		var doc string
		if err := rows.Scan(&doc); err != nil {
			return nil, err
		}
		var t domain.Todo
		if err := json.Unmarshal([]byte(doc), &t); err != nil {
			return nil, fmt.Errorf("unmarshal todo: %w", err)
		}
		list = append(list, &t)
	}
	return list, rows.Err()
}

func (r *TodoRepo) Delete(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	q := fmt.Sprintf(`DELETE FROM [%s] WHERE [id] = @id`, r.tableName)
	_, err := r.db.ExecContext(ctx, q, sql.Named("id", id))
	return err
}
