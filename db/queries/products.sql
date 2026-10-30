-- name: CreateProduct :one
INSERT INTO products (name, description, price, stock)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetProductByID :one
SELECT * FROM products WHERE id = $1 AND deleted_at IS NULL;

-- name: ListProducts :many
SELECT * FROM products
WHERE deleted_at IS NULL
  AND (sqlc.arg(q)::text = '' OR lower(name) LIKE '%' || lower(sqlc.arg(q)::text) || '%')
ORDER BY
  CASE WHEN sqlc.arg(sort)::text = 'price_asc'  THEN price END ASC,
  CASE WHEN sqlc.arg(sort)::text = 'price_desc' THEN price END DESC,
  id ASC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountProducts :one
SELECT count(*) FROM products
WHERE deleted_at IS NULL
  AND (sqlc.arg(q)::text = '' OR lower(name) LIKE '%' || lower(sqlc.arg(q)::text) || '%');

-- name: UpdateProduct :one
UPDATE products
SET name = $2, description = $3, price = $4, stock = $5, updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteProduct :execrows
UPDATE products SET deleted_at = now(), updated_at = now()
WHERE id = $1 AND deleted_at IS NULL;

-- name: DeductProductStock :one
-- Atomic stock check + reduction; no row returned means out of stock (or product missing).
UPDATE products
SET stock = stock - sqlc.arg(quantity)::int, updated_at = now()
WHERE id = sqlc.arg(id) AND stock >= sqlc.arg(quantity)::int AND deleted_at IS NULL
RETURNING *;

-- name: RestoreProductStock :exec
UPDATE products
SET stock = stock + sqlc.arg(quantity)::int, updated_at = now()
WHERE id = sqlc.arg(id);
