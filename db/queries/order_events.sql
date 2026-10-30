-- name: CreateOrderEvent :one
INSERT INTO order_events (order_id, event_type, payload)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListOrderEventsByOrderID :many
SELECT * FROM order_events WHERE order_id = $1 ORDER BY id;
