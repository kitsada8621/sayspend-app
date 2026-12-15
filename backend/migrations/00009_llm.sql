-- +goose Up
CREATE TABLE llm_settings (
    user_id           uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    provider          text NOT NULL CHECK (provider IN ('openai', 'anthropic', 'gemini', 'openaiCompatible')),
    base_url          text,
    model             text NOT NULL,
    -- AES-GCM ciphertext, never the key itself.
    encrypted_api_key bytea
);

-- A withdrawal is recorded on the row, never deleted.
CREATE TABLE consents (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    version      text NOT NULL,
    accepted_at  timestamptz NOT NULL,
    withdrawn_at timestamptz
);
CREATE INDEX consents_user_id_idx ON consents (user_id);
CREATE UNIQUE INDEX consents_one_active_idx ON consents (user_id, version) WHERE withdrawn_at IS NULL;

-- +goose Down
DROP TABLE consents;
DROP TABLE llm_settings;
