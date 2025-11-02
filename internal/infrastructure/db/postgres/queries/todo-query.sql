-- name: GetTodo :one
SELECT * FROM todos
WHERE id = $1 LIMIT 1;

-- name: ListTodos :many
SELECT * FROM todos
    ORDER BY id ASC;


-- name: CreateTodo :one
INSERT INTO todos (
    title, done, created_at
) VALUES (
             $1, $2, $3
         )
    RETURNING *;

-- name: UpdateTodo :exec
UPDATE todos
set title = $2,
    done = $3
WHERE id = $1;

-- name: DeleteTodo :exec
DELETE FROM todos
WHERE id = $1;