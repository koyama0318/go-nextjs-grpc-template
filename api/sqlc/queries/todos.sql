-- name: GetTodoByID :one
SELECT * FROM todos
WHERE id = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: ListTodosByUserID :many
SELECT * FROM todos
WHERE user_id = $1 AND deleted_at IS NULL
ORDER BY created_at DESC;

-- name: CreateTodo :one
INSERT INTO todos (
    user_id,
    title,
    description,
    completed
) VALUES (
    $1, $2, $3, $4
)
RETURNING *;

-- name: UpdateTodo :one
UPDATE todos
SET
    title = $1,
    description = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $3 AND deleted_at IS NULL
RETURNING *;

-- name: CompleteTodo :one
UPDATE todos
SET
    completed = true,
    completed_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: DeleteTodo :exec
UPDATE todos
SET deleted_at = CURRENT_TIMESTAMP
WHERE id = $1;
