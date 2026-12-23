-- +goose Up
CREATE TABLE orders (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    total_price BIGINT NOT NULL CHECK (total_price >= 0),
    status TEXT NOT NULL CHECK (status IN ('new', 'processing', 'completed', 'cancelled')),
    history JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT orders_history_is_array CHECK (jsonb_typeof(history) = 'array')
);

CREATE TABLE order_items (
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    item_number INTEGER NOT NULL CHECK (item_number > 0),
    name TEXT NOT NULL CHECK (length(trim(name)) > 0),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    price BIGINT NOT NULL CHECK (price > 0),

    PRIMARY KEY (order_id, item_number)
);

-- +goose Down
DROP TABLE order_items;
DROP TABLE orders;
