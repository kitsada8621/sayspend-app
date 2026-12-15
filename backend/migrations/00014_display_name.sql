-- +goose Up
-- A User may set a display name. Null means none: it is never stored empty.
ALTER TABLE users
    ADD COLUMN display_name text,
    ADD CONSTRAINT users_display_name_length CHECK (display_name IS NULL OR char_length(display_name) BETWEEN 1 AND 100);

-- +goose Down
ALTER TABLE users
    DROP CONSTRAINT users_display_name_length,
    DROP COLUMN display_name;
