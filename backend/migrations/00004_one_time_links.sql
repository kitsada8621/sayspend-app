-- +goose Up
-- Invitation and Reset Links. Only the hash of a link's token is kept.
CREATE TABLE one_time_links (
    token_hash bytea       PRIMARY KEY,
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    purpose    text        NOT NULL CHECK (purpose IN ('invitation', 'passwordReset')),
    expires_at timestamptz NOT NULL,
    used_at    timestamptz
);
CREATE INDEX one_time_links_user_id_purpose_idx ON one_time_links (user_id, purpose);

-- +goose Down
DROP TABLE one_time_links;
