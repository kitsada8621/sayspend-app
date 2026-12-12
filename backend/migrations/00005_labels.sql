-- +goose Up
-- Categories and Payment Methods. A name is unique per User whatever its case, and the same
-- index serves the list, which is ordered by name.
CREATE TABLE categories (
    id      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name    text NOT NULL
);
CREATE UNIQUE INDEX categories_user_id_name_idx ON categories (user_id, lower(name));

CREATE TABLE payment_methods (
    id      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name    text NOT NULL
);
CREATE UNIQUE INDEX payment_methods_user_id_name_idx ON payment_methods (user_id, lower(name));

-- +goose Down
DROP TABLE payment_methods;
DROP TABLE categories;
