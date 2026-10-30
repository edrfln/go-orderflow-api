-- name: CreateOrderEvent :one
INSERT INTO order_events (order_id, event_type, payload)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListOrderEventsByOrderID :many
SELECT * FROM order_events WHERE order_id = $1 ORDER BY id;

-- name: CreateOrderEventOnce :execrows
-- Idempotent insert: does nothing if the order already has an event of this type.
INSERT INTO order_events (order_id, event_type, payload)
SELECT sqlc.arg(order_id)::bigint, sqlc.arg(event_type)::text, sqlc.arg(payload)::jsonb
WHERE NOT EXISTS (
  SELECT 1 FROM order_events
  WHERE order_id = sqlc.arg(order_id)::bigint AND event_type = sqlc.arg(event_type)::text
);
