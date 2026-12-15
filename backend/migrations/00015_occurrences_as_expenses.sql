-- +goose Up
-- An Expense may record one Occurrence of a Fixed Cost (ADR 0007). The Occurrence is only the pair
-- (Fixed Cost, Month) and exists in no table of its own: it is recorded while an Expense holds
-- the pair, and at most one Expense does. Months are stored as their first day.
ALTER TABLE expenses
    ADD COLUMN occurrence_fixed_cost_id uuid REFERENCES fixed_costs (id) ON DELETE CASCADE,
    ADD COLUMN occurrence_month date,
    ADD CONSTRAINT expenses_occurrence_check CHECK (
        (occurrence_fixed_cost_id IS NULL) = (occurrence_month IS NULL)
        AND (occurrence_month IS NULL OR occurrence_month = date_trunc('month', occurrence_month)::date));
CREATE UNIQUE INDEX expenses_occurrence_key ON expenses (occurrence_fixed_cost_id, occurrence_month);

-- A paid OccurrenceRecord becomes a paid Expense dated the first day of its Month, so that the
-- installments paid do not change. It takes the actual amount, or else the amount in effect then.
-- A record holding only an actual amount is dropped with the table.
INSERT INTO expenses (user_id, name, amount, date, category_id, payment_method_id, paid,
                      occurrence_fixed_cost_id, occurrence_month)
SELECT f.user_id, f.name,
       coalesce(r.actual_amount,
                (SELECT v.amount FROM fixed_cost_versions v
                 WHERE v.fixed_cost_id = f.id AND v.effective_from <= r.month
                 ORDER BY v.effective_from DESC LIMIT 1),
                (SELECT v.amount FROM fixed_cost_versions v
                 WHERE v.fixed_cost_id = f.id ORDER BY v.effective_from LIMIT 1)),
       r.month, f.category_id, f.payment_method_id, true, f.id, r.month
FROM fixed_cost_occurrences r
JOIN fixed_costs f ON f.id = r.fixed_cost_id
WHERE r.paid;

DROP TABLE fixed_cost_occurrences;

-- +goose Down
-- The paid Expenses stay as they are; only the link and its record come back.
CREATE TABLE fixed_cost_occurrences (
    fixed_cost_id uuid NOT NULL REFERENCES fixed_costs (id) ON DELETE CASCADE,
    month         date NOT NULL,
    actual_amount numeric(18, 2) CHECK (actual_amount > 0),
    paid          boolean NOT NULL DEFAULT false,
    PRIMARY KEY (fixed_cost_id, month)
);
INSERT INTO fixed_cost_occurrences (fixed_cost_id, month, actual_amount, paid)
SELECT occurrence_fixed_cost_id, occurrence_month, amount, paid
FROM expenses
WHERE occurrence_fixed_cost_id IS NOT NULL;

DROP INDEX expenses_occurrence_key;
ALTER TABLE expenses
    DROP CONSTRAINT expenses_occurrence_check,
    DROP COLUMN occurrence_month,
    DROP COLUMN occurrence_fixed_cost_id;
