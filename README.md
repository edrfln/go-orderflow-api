# OrderFlow — Order Management REST API & Async Worker

[![CI](https://github.com/rosa/go-orderflow-api/actions/workflows/ci.yml/badge.svg)](https://github.com/rosa/go-orderflow-api/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/rosa/go-orderflow-api)](https://goreportcard.com/report/github.com/rosa/go-orderflow-api)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**OrderFlow** is a production-style, layered order management REST API and asynchronous worker written in Go (latest stable). It demonstrates clean architecture, concurrency-safe database transactions (no overselling), JWT role-based access control, Redis-backed background processing, Swagger/OpenAPI documentation, and containerized Docker Compose deployment.

---

## Architecture Overview

```
                      +---------------------------------------+
                      |       HTTP Clients (REST / cURL)      |
                      +-------------------+-------------------+
                                          |
                                          v
+-----------------------------------------------------------------------------------+
| OrderFlow API Service (cmd/api)                                                  |
|                                                                                   |
|  [ Gin Engine ] -> [ Middlewares: Auth (JWT), RBAC, slog, Recovery ]              |
|        |                                                                          |
|        v                                                                          |
|  [ Handlers & DTO Validation ] -> [ Domain Services ]                             |
|                                           |                                       |
|               +---------------------------+---------------------------+           |
|               | (Tx Orchestration)                                    |           |
|               v                                                       v           |
|      [ Repository Interfaces ]                               [ Asynq Client ]     |
|               |                                                       |           |
+---------------|-------------------------------------------------------|-----------+
                | (SQL queries via sqlc / pgxpool)                      |
                v                                                       v
     +--------------------+                                   +--------------------+
     |   PostgreSQL 16    |                                   |      Redis 7       |
     | (ACID Transactions)|                                   |  (Job Queue Broker)|
     +--------------------+                                   +--------------------+
                ^                                                       |
                | (Audit Logs / Events)                                 | (Dequeue)
                |                                                       v
+---------------|-------------------------------------------------------------------+
| OrderFlow Worker Service (cmd/worker)                                             |
|                                                                                   |
|  [ Asynq Server ] -> [ OrderWorker ] -> Simulated Email Notification               |
+-----------------------------------------------------------------------------------+
```

---

## Tech Stack

| Component | Choice | Reason |
| :--- | :--- | :--- |
| **Language** | Go 1.26 | Clean, idiomatic, high-performance concurrent backend |
| **Web Framework** | Gin | High-throughput, battle-tested HTTP routing & middleware |
| **Database** | PostgreSQL 16 | Relational consistency, row-level locking, ACID compliance |
| **DB Driver / Codegen** | pgx/v5 + sqlc | 100% type-safe SQL compilation without ORM overhead |
| **Migrations** | golang-migrate | Version-controlled idempotent schema migrations |
| **Authentication** | golang-jwt/jwt/v5 + bcrypt | Secure password hashing & stateless JWT token validation |
| **Task Queue** | Redis 7 + asynq | Reliable background jobs with retries and deduplication |
| **Validation** | go-playground/validator | Declarative struct-tag input validation |
| **API Docs** | swaggo/swag + Swagger UI | Interactive OpenAPI documentation at `/swagger/index.html` |
| **Testing** | testing, testify, testcontainers-go | Fast unit tests + ephemeral real-PostgreSQL integration tests |
| **Containerization** | Docker + Docker Compose | One-command local development and production deployment |

---

## Key Engineering Decisions

### 1. Concurrency-Safe Stock Management (Zero Overselling)
Stock reduction occurs inside a single database transaction using an atomic condition:
```sql
UPDATE products
SET stock = stock - $1, updated_at = now()
WHERE id = $2 AND stock >= $1 AND deleted_at IS NULL
RETURNING *;
```
If `rows_affected == 0`, the transaction rolls back immediately with `OUT_OF_STOCK`, returning `409 Conflict` to the client. Multi-item orders sort product IDs deterministically prior to acquisition to prevent database deadlocks.

### 2. Money Stored as Integer (Smallest Currency Unit)
All monetary values (`price`, `unit_price`, `total_amount`) are stored as `BIGINT` representing cents/smallest units. This completely eliminates floating-point rounding errors.

### 3. Historical Price Snapshotting
When an order is created, the item's current unit price is copied into `order_items.unit_price`. Subsequent price adjustments on the product catalog never modify the total or unit prices of past orders.

### 4. Asynchronous Queue Processing & Idempotency
Order creation is not blocked by email dispatch. Once the database transaction commits, a task (`order:confirmation`) is dispatched to Redis via `asynq`. The worker simulates dispatch and writes a `confirmation_sent` event into `order_events` using an idempotent `INSERT ... WHERE NOT EXISTS` query, safeguarding against duplicate deliveries.

### 5. Clean Layered Architecture
Each layer strictly depends only on interfaces defined below it:
`Handler -> Service -> Repository Interface -> Postgres Implementation (sqlc)`.

---

## Quickstart (Run in 2 Commands)

### Prerequisites
- Docker & Docker Compose installed

### 1. Start the stack
```bash
cp .env.example .env
docker compose up --build -d
```

### 2. Seed demo data
```bash
make seed
```

The stack is now up and running:
- **API Server**: http://localhost:8080
- **Swagger Documentation**: http://localhost:8080/swagger/index.html
- **Health Check**: http://localhost:8080/api/v1/health

---

## Pre-seeded Accounts

| Role | Email | Password |
| :--- | :--- | :--- |
| **Admin** | `admin@orderflow.dev` | `AdminPass123!` |
| **Customer** | `customer@orderflow.dev` | `CustomerPass123!` |

---

## API Endpoints

All endpoints are prefixed with `/api/v1`.

### System
- `GET /health` — Liveness check (DB & Redis ping)
- `GET /swagger/*any` — Interactive Swagger UI

### Authentication
- `POST /auth/register` — Create customer account
- `POST /auth/login` — Authenticate and receive JWT Bearer token
- `GET /me` — Current authenticated user profile

### Products
- `GET /products` — List products (pagination: `page`, `limit`; search: `q`; sort: `price_asc|price_desc`)
- `GET /products/:id` — Get product detail
- `POST /products` — Create product *(Admin only)*
- `PUT /products/:id` — Update product *(Admin only)*
- `DELETE /products/:id` — Soft-delete product *(Admin only)*

### Orders
- `POST /orders` — Place order with items *(Customer only; atomic stock deduction + async job)*
- `GET /orders` — List current user's orders *(Customer only; paginated)*
- `GET /orders/:id` — Get order details with line items and event log *(Customer only)*
- `POST /orders/:id/cancel` — Cancel pending order and restore stock *(Customer only)*
- `GET /admin/orders` — List all orders across users, filter by `status` *(Admin only)*
- `PATCH /admin/orders/:id/status` — Move order through state machine *(Admin only)*

---

## Example cURL Recipes

### 1. Login as Customer
```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"customer@orderflow.dev","password":"CustomerPass123!"}' \
  | python3 -c "import sys, json; print(json.load(sys.stdin)['data']['access_token'])")

echo "Access Token: $TOKEN"
```

### 2. Search Products
```bash
curl -s "http://localhost:8080/api/v1/products?q=keyboard&sort=price_asc" | python3 -m json.tool
```

### 3. Place an Order
```bash
curl -s -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "items": [
      { "product_id": 4, "quantity": 1 },
      { "product_id": 1, "quantity": 2 }
    ]
  }' | python3 -m json.tool
```

### 4. Inspect Order Details & Event Audit Log
```bash
# Replace 1 with your order ID
curl -s http://localhost:8080/api/v1/orders/1 \
  -H "Authorization: Bearer $TOKEN" | python3 -m json.tool
```

### 5. Check Worker Logs for Asynchronous Confirmation
```bash
docker compose logs worker
```

---

## Running Tests

Unit tests and integration tests with **Testcontainers**:
```bash
# Run all tests (unit tests + real PostgreSQL ephemeral testcontainer)
make test
```

Or run tests manually:
```bash
go test -v -race -count=1 ./...
```

---

## Local Development Workflow

If developing locally without running API/worker in Docker:
```bash
# 1. Start Postgres and Redis in background
make dev-up

# 2. Run migrations
make migrate-up

# 3. Seed demo catalog
make seed

# 4. Run API and Worker in separate terminals
make run-api
make run-worker
```

---

## License

MIT License. Free to use as reference or portfolio template.

