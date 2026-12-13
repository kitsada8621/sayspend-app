-- +goose Up
-- Changes the agent proposed. They change nothing until the User confirms.
CREATE TABLE proposals (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    conversation_id uuid NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    -- Empty while the reply that shows it is being written.
    message_id      uuid REFERENCES messages (id) ON DELETE CASCADE,
    -- Keeps the cards of one message in the order they were proposed.
    seq             bigint GENERATED ALWAYS AS IDENTITY,
    entity          text NOT NULL CHECK (entity IN ('expense', 'occurrence', 'fixedCost', 'income', 'category', 'paymentMethod')),
    action          text NOT NULL CHECK (action IN ('create', 'update', 'delete')),
    status          text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'cancelled')),
    payload         jsonb NOT NULL,
    created_at      timestamptz NOT NULL,
    resolved_at     timestamptz
);
CREATE INDEX proposals_message_id_idx ON proposals (message_id, seq);
-- Found when a User or a Conversation is deleted.
CREATE INDEX proposals_user_id_idx ON proposals (user_id);
CREATE INDEX proposals_conversation_id_idx ON proposals (conversation_id);

-- +goose Down
DROP TABLE proposals;
