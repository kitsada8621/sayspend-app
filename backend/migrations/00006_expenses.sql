-- +goose Up
-- Expenses. The label keys carry user_id, so the database itself refuses an Expense that
-- names another User's Category or Payment Method. Deleting a label empties only its column.
ALTER TABLE categories ADD CONSTRAINT categories_id_user_id_key UNIQUE (id, user_id);
ALTER TABLE payment_methods ADD CONSTRAINT payment_methods_id_user_id_key UNIQUE (id, user_id);

CREATE TABLE expenses (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name              text NOT NULL,
    amount            numeric(18, 2) NOT NULL CHECK (amount > 0),
    date              date NOT NULL,
    category_id       uuid,
    payment_method_id uuid,
    paid              boolean NOT NULL DEFAULT false,
    note              text,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT expenses_category_fkey FOREIGN KEY (category_id, user_id)
        REFERENCES categories (id, user_id) ON DELETE SET NULL (category_id),
    CONSTRAINT expenses_payment_method_fkey FOREIGN KEY (payment_method_id, user_id)
        REFERENCES payment_methods (id, user_id) ON DELETE SET NULL (payment_method_id)
);
-- The list: one User's Expenses in a date range, newest first.
CREATE INDEX expenses_user_id_date_idx ON expenses (user_id, date DESC, created_at DESC, id);
-- The Paid Status filter.
CREATE INDEX expenses_user_id_paid_date_idx ON expenses (user_id, paid, date DESC);
-- Found when a label is deleted.
CREATE INDEX expenses_category_id_idx ON expenses (category_id);
CREATE INDEX expenses_payment_method_id_idx ON expenses (payment_method_id);

-- +goose Down
DROP TABLE expenses;
ALTER TABLE payment_methods DROP CONSTRAINT payment_methods_id_user_id_key;
ALTER TABLE categories DROP CONSTRAINT categories_id_user_id_key;
