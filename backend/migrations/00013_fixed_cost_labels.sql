-- +goose Up
-- A Fixed Cost may carry a Category and a Payment Method, with the same guarantee as an Expense:
-- the keys carry user_id, so the database refuses another User's label, and deleting a label
-- empties only its column.
ALTER TABLE fixed_costs
    ADD COLUMN category_id uuid,
    ADD COLUMN payment_method_id uuid,
    ADD CONSTRAINT fixed_costs_category_fkey FOREIGN KEY (category_id, user_id)
        REFERENCES categories (id, user_id) ON DELETE SET NULL (category_id),
    ADD CONSTRAINT fixed_costs_payment_method_fkey FOREIGN KEY (payment_method_id, user_id)
        REFERENCES payment_methods (id, user_id) ON DELETE SET NULL (payment_method_id);
-- Found when a label is deleted.
CREATE INDEX fixed_costs_category_id_idx ON fixed_costs (category_id);
CREATE INDEX fixed_costs_payment_method_id_idx ON fixed_costs (payment_method_id);

-- +goose Down
DROP INDEX fixed_costs_payment_method_id_idx;
DROP INDEX fixed_costs_category_id_idx;
ALTER TABLE fixed_costs
    DROP CONSTRAINT fixed_costs_payment_method_fkey,
    DROP CONSTRAINT fixed_costs_category_fkey,
    DROP COLUMN payment_method_id,
    DROP COLUMN category_id;
