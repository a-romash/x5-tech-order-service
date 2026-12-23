-- +goose Up
CREATE TABLE orders (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    total_price bigint NOT NULL CHECK (total_price > 0),
    status text NOT NULL CHECK (status IN ('new', 'processing', 'completed', 'cancelled')),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);

CREATE INDEX orders_created_at_id ON orders (created_at, id);

CREATE TABLE order_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id uuid NOT NULL REFERENCES orders ON DELETE CASCADE,
    position integer NOT NULL CHECK (position >= 0),
    name text NOT NULL CHECK (btrim(name) <> ''),
    quantity bigint NOT NULL CHECK (quantity > 0),
    price bigint NOT NULL CHECK (price > 0),
    UNIQUE (order_id, position)
);

CREATE TABLE status_history (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id uuid NOT NULL REFERENCES orders ON DELETE CASCADE,
    status text NOT NULL CHECK (status IN ('new', 'processing', 'completed', 'cancelled')),
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    sequence bigint GENERATED ALWAYS AS IDENTITY,
    UNIQUE (order_id, sequence)
);

-- +goose Down
DROP TABLE status_history;
DROP TABLE order_items;
DROP TABLE orders;
