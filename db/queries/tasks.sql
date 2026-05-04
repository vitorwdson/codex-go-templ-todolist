-- name: CreateTask :one
INSERT INTO tasks (user_id, title, description, position, is_completed, created_at, updated_at)
VALUES (
  sqlc.arg(user_id),
  sqlc.arg(title),
  sqlc.arg(description),
  COALESCE((
    SELECT MAX(position) + 1
    FROM tasks
    WHERE tasks.user_id = sqlc.arg(user_id)
      AND tasks.deleted_at IS NULL
  ), 1),
  FALSE,
  CURRENT_TIMESTAMP,
  CURRENT_TIMESTAMP
)
RETURNING *;

-- name: ListActiveTasksByUser :many
SELECT *
FROM tasks
WHERE user_id = ?
  AND deleted_at IS NULL
ORDER BY position ASC, created_at ASC, id ASC;

-- name: ListActiveTaskIDsByUser :many
SELECT id
FROM tasks
WHERE user_id = ?
  AND deleted_at IS NULL
ORDER BY position ASC, created_at ASC, id ASC;

-- name: UpdateTaskPosition :exec
UPDATE tasks
SET position = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
  AND user_id = ?
  AND deleted_at IS NULL;

-- name: CompleteTask :exec
UPDATE tasks
SET is_completed = TRUE,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
  AND user_id = ?
  AND deleted_at IS NULL;

-- name: SoftDeleteTask :exec
UPDATE tasks
SET deleted_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
  AND user_id = ?
  AND deleted_at IS NULL;
