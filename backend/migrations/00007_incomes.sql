-- +goose Up
-- Incomes. Months are stored as their first day. Totals are computed on read, never stored.
CREATE TABLE incomes (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE INDEX incomes_user_id_created_at_idx ON incomes (user_id, created_at, id);

CREATE TABLE income_periods (
    income_id  uuid NOT NULL REFERENCES incomes (id) ON DELETE CASCADE,
    from_month date NOT NULL,
    to_month   date CHECK (to_month >= from_month),
    PRIMARY KEY (income_id, from_month)
);

CREATE TABLE income_versions (
    income_id      uuid NOT NULL REFERENCES incomes (id) ON DELETE CASCADE,
    effective_from date NOT NULL,
    amount         numeric(18, 2) NOT NULL CHECK (amount > 0),
    PRIMARY KEY (income_id, effective_from)
);

-- +goose Down
DROP TABLE income_versions;
DROP TABLE income_periods;
DROP TABLE incomes;
