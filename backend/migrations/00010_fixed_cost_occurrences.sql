-- +goose Up
-- What a User recorded for an Occurrence. The Occurrences themselves are computed on read, so
-- a row exists only for a Month with an actual amount or ticked paid.
CREATE TABLE fixed_cost_occurrences (
    fixed_cost_id uuid NOT NULL REFERENCES fixed_costs (id) ON DELETE CASCADE,
    month         date NOT NULL,
    actual_amount numeric(18, 2) CHECK (actual_amount > 0),
    paid          boolean NOT NULL DEFAULT false,
    PRIMARY KEY (fixed_cost_id, month)
);

-- +goose Down
DROP TABLE fixed_cost_occurrences;
