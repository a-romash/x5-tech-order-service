-- name: CreateOrder :one
INSERT INTO orders (total_price, status) VALUES ($1, $2) RETURNING *;

-- name: AddItem :exec
INSERT INTO order_items (order_id, position, name, quantity, price)
VALUES ($1, $2, $3, $4, $5);

-- name: ReadOrders :many
SELECT sqlc.embed(orders), order_items.name, order_items.quantity, order_items.price
FROM orders JOIN order_items ON orders.id = order_items.order_id
WHERE sqlc.arg(list_all)::boolean OR orders.id = sqlc.arg(id)
ORDER BY orders.created_at, orders.id, order_items.position;

-- name: ChangeStatus :execrows
UPDATE orders SET status = sqlc.arg(next_status)
WHERE id = sqlc.arg(id) AND status = sqlc.arg(previous_status);

-- name: AddHistory :exec
INSERT INTO status_history (order_id, status, changed_at)
VALUES ($1, $2, COALESCE(sqlc.narg(created_at)::timestamptz, clock_timestamp()));

-- name: History :many
SELECT status, changed_at FROM status_history WHERE order_id = $1 ORDER BY sequence;
