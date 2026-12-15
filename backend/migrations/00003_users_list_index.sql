-- +goose Up
-- The Admin lists Users from the oldest, with an optional status filter.
CREATE INDEX users_created_at_id_idx ON users (created_at, id);
CREATE INDEX users_status_created_at_id_idx ON users (status, created_at, id);

-- Every change by an Admin locks the active Admins.
CREATE INDEX users_role_status_id_idx ON users (role, status, id);

-- +goose Down
DROP INDEX users_role_status_id_idx;
DROP INDEX users_status_created_at_id_idx;
DROP INDEX users_created_at_id_idx;
