-- +goose Up
-- Fixed Costs. Months are stored as their first day. Occurrences are computed on read, never stored.
CREATE TABLE fixed_costs (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name              text NOT NULL,
    installment_count integer CHECK (installment_count BETWEEN 1 AND 600),
    created_at        timestamptz NOT NULL DEFAULT now(),
    deleted_at        timestamptz
);
CREATE INDEX fixed_costs_user_id_created_at_idx ON fixed_costs (user_id, created_at, id);

CREATE TABLE fixed_cost_periods (
    fixed_cost_id uuid NOT NULL REFERENCES fixed_costs (id) ON DELETE CASCADE,
    from_month    date NOT NULL,
    to_month      date CHECK (to_month >= from_month),
    PRIMARY KEY (fixed_cost_id, from_month)
);

CREATE TABLE fixed_cost_versions (
    fixed_cost_id  uuid NOT NULL REFERENCES fixed_costs (id) ON DELETE CASCADE,
    effective_from date NOT NULL,
    amount         numeric(18, 2) NOT NULL CHECK (amount > 0),
    PRIMARY KEY (fixed_cost_id, effective_from)
);

-- +goose Down
DROP TABLE fixed_cost_versions;
DROP TABLE fixed_cost_periods;
DROP TABLE fixed_costs;
