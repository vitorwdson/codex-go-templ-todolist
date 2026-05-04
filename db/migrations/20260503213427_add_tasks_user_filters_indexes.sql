-- +goose Up
-- +goose StatementBegin
CREATE INDEX idx_tasks_user_deleted_at ON tasks(user_id, deleted_at);
CREATE INDEX idx_tasks_user_is_completed ON tasks(user_id, is_completed);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_tasks_user_is_completed;
DROP INDEX IF EXISTS idx_tasks_user_deleted_at;
-- +goose StatementEnd
