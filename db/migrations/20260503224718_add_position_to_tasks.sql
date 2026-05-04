-- +goose Up
-- +goose StatementBegin
ALTER TABLE tasks ADD COLUMN position INTEGER NOT NULL DEFAULT 0;

WITH ranked AS (
    SELECT
        id,
        ROW_NUMBER() OVER (
            PARTITION BY user_id
            ORDER BY created_at ASC, id ASC
        ) AS new_position
    FROM tasks
    WHERE deleted_at IS NULL
)
UPDATE tasks
SET position = (
    SELECT ranked.new_position
    FROM ranked
    WHERE ranked.id = tasks.id
)
WHERE id IN (SELECT id FROM ranked);

CREATE INDEX idx_tasks_user_deleted_at_position ON tasks(user_id, deleted_at, position);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_tasks_user_deleted_at_position;
ALTER TABLE tasks DROP COLUMN position;
-- +goose StatementEnd
