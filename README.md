# AP2 Assignment 1 — Order & Payment Microservices

A two-service platform built in Go following Clean Architecture principles. The system consists of an **Order Service** and a **Payment Service** communicating via REST.

---

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                         Client (curl / Postman)                 │
└──────────────┬──────────────────────────────┬───────────────────┘
               │                              │
               ▼                              ▼
┌──────────────────────────┐   ┌──────────────────────────────┐
│      ORDER SERVICE       │   │      PAYMENT SERVICE         │
│      (port 8082)         │   │      (port 8081)             │
│                          │   │                              │
│  ┌────────────────────┐  │   │  ┌────────────────────────┐  │
│  │  Transport (HTTP)  │  │   │  │  Transport (HTTP)      │  │
│  │  - Gin Handlers    │──┼───┼─▶│  - Gin Handlers        │  │
│  │  - Payment Client  │  │   │  └──────────┬─────────────┘  │
│  └────────┬───────────┘  │   │             │                │
│           │              │   │             ▼                │
│  ┌────────▼───────────┐  │   │  ┌────────────────────────┐  │
│  │  Use Cases         │  │   │  │  Use Cases             │  │
│  │  - CreateOrder     │  │   │  │  - ProcessPayment      │  │
│  │  - GetOrder        │  │   │  │  - GetPaymentByOrderID │  │
│  │  - CancelOrder     │  │   │  └──────────┬─────────────┘  │
│  └────────┬───────────┘  │   │             │                │
│           │              │   │             ▼                │
│  ┌────────▼───────────┐  │   │  ┌────────────────────────┐  │
│  │  Repository (Port) │  │   │  │  Repository (Port)     │  │
│  │  - PostgreSQL impl │  │   │  │  - PostgreSQL impl     │  │
│  └────────┬───────────┘  │   │  └──────────┬─────────────┘  │
│           │              │   │             │                │
└───────────┼──────────────┘   └─────────────┼────────────────┘
            │                                │
            ▼                                ▼
   ┌─────────────────┐             ┌─────────────────┐
   │   order_db      │             │   payment_db    │
   │  (PostgreSQL)   │             │  (PostgreSQL)   │
   └─────────────────┘             └─────────────────┘
```

---

## Architecture Decisions

### 1. Clean Architecture (per service)
Each service follows a strict layered architecture:
- **Domain Layer** (`internal/domain/`): Core business entities and error definitions. No external dependencies.
- **Use Case Layer** (`internal/usecase/`): Business logic and orchestration. Depends only on domain and repository interfaces (ports).
- **Repository Layer** (`internal/repository/`): Interface definitions (ports) and PostgreSQL implementations.
- **Transport Layer** (`internal/transport/http/`): Thin HTTP handlers using Gin. Parse request → call use case → return response.
- **App Layer** (`internal/app/`): Composition root — wires all dependencies together.

**Dependency Rule**: Dependencies point inward. Domain knows nothing about HTTP, databases, or frameworks.

### 2. Bounded Contexts & Service Decomposition
- **Order Service** owns the `orders` table in `order_db`. It manages order lifecycle (create, read, cancel).
- **Payment Service** owns the `payments` table in `payment_db`. It processes payment authorization.
- **No shared database**: Each service has its own dedicated PostgreSQL database.
- **No shared code/models**: Each service defines its own domain entities independently.

### 3. Dependency Inversion
- `OrderRepository` and `PaymentRepository` are interfaces (ports) in the repository package.
- `PaymentClient` is an interface (port) in the use case package — the Order Service doesn't know it communicates over HTTP.
- Concrete implementations are injected via the Composition Root (`main.go` → `app.Run()`).

### 4. Manual Dependency Injection
All dependencies are wired manually in `internal/app/app.go` — no DI framework. The composition root:
1. Reads configuration from environment variables.
2. Creates the database connection.
3. Creates repository implementations.
4. Creates an `http.Client` with a 2-second timeout.
5. Creates the HTTP payment client (adapter).
6. Creates use cases with injected dependencies.
7. Creates handlers and the router.

---

## Failure Handling

### Payment Service Unavailable
When the Payment Service is down or slow:
1. The `http.Client` has a **2-second timeout** — the Order Service will not hang indefinitely.
2. The Order Service returns **503 Service Unavailable** to the client.
3. The order is marked as **"Failed"** in the database.

**Design choice — "Failed" vs "Pending"**: We mark the order as "Failed" because:
- It provides clear feedback to the client that the order did not go through.
- A "Pending" order could be mistaken for one that is still being processed.
- The client can simply retry with a new request (or use idempotency keys).

### Payment Declined
When the amount exceeds the limit (> 100000 cents / $1000):
- Payment Service returns status "Declined".
- Order Service marks the order as "Failed".

---

## Business Rules

| Rule | Implementation |
|------|---------------|
| Financial accuracy | `int64` for all monetary amounts (in cents). No `float64`. |
| Amount validation | Amount must be > 0 (enforced in both services). |
| Cancel invariant | Only "Pending" orders can be cancelled. "Paid" orders return 409 Conflict. |
| Payment limit | Amounts > 100000 cents are declined by Payment Service. |
| Timeout | Order Service uses `http.Client{Timeout: 2 * time.Second}`. |
| Idempotency (Bonus) | `Idempotency-Key` header prevents duplicate orders. |

---

## Setup & Running

### Prerequisites
- Go 1.21+
- PostgreSQL

### 1. Create Databases
```sql
CREATE DATABASE order_db;
CREATE DATABASE payment_db;
```

### 2. Run Migrations
```bash
psql -U postgres -d order_db -f order-service/migrations/001_create_orders.sql
psql -U postgres -d payment_db -f payment-service/migrations/001_create_payments.sql
```

### 3. Configure Environment Variables (optional)
```bash
# Order Service (defaults shown)
export DB_HOST=localhost
export DB_PORT=5433
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=order_db
export SERVER_PORT=8082
export PAYMENT_SERVICE_URL=http://localhost:8081

# Payment Service (defaults shown)
export DB_HOST=localhost
export DB_PORT=5434
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=payment_db
export SERVER_PORT=8081
```

### 4. Start Services
```bash
# Terminal 1 — Payment Service (start first)
cd payment-service
go run cmd/payment-service/main.go

# Terminal 2 — Order Service
cd order-service
go run cmd/order-service/main.go
```

---

## API Examples

### Create Order (success)
```bash
curl -X POST http://localhost:8082/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id": "cust-1", "item_name": "Laptop", "amount": 15000}'
```
Response (201):
```json
{
  "id": "uuid",
  "customer_id": "cust-1",
  "item_name": "Laptop",
  "amount": 15000,
  "status": "Paid"
}
```

### Create Order (payment declined — amount too high)
```bash
curl -X POST http://localhost:8082/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id": "cust-2", "item_name": "Car", "amount": 200000}'
```
Response (201):
```json
{
  "id": "uuid",
  "customer_id": "cust-2",
  "item_name": "Car",
  "amount": 200000,
  "status": "Failed"
}
```

### Create Order with Idempotency Key (Bonus)
```bash
curl -X POST http://localhost:8082/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: unique-key-123" \
  -d '{"customer_id": "cust-1", "item_name": "Phone", "amount": 5000}'
```
Sending the same request again with the same `Idempotency-Key` returns the existing order.

### Get Order
```bash
curl http://localhost:8082/orders/{order_id}
```

### Cancel Order
```bash
curl -X PATCH http://localhost:8082/orders/{order_id}/cancel
```
Response (200) if Pending, (409) if Paid.

### Get Payment Status
```bash
curl http://localhost:8081/payments/{order_id}
```

### Test Failure Scenario (Payment Service down)
```bash
# Stop the Payment Service, then:
curl -X POST http://localhost:8082/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id": "cust-3", "item_name": "Book", "amount": 1500}'
```
Response (503):
```json
{
  "error": "payment service unavailable",
  "order": {
    "id": "uuid",
    "customer_id": "cust-3",
    "item_name": "Book",
    "amount": 1500,
    "status": "Failed"
  }
}
```

---

## Project Structure

```
APassignment/
├── order-service/
│   ├── cmd/
│   │   └── order-service/
│   │       └── main.go              # Entry point
│   ├── internal/
│   │   ├── domain/                   # Order entity, errors
│   │   ├── usecase/                  # Business logic, PaymentClient port
│   │   ├── repository/              # OrderRepository port + PostgreSQL impl
│   │   ├── transport/http/           # Gin handlers, router, HTTP payment client
│   │   └── app/                      # Composition root (DI wiring)
│   └── migrations/                   # SQL schema
├── payment-service/
│   ├── cmd/
│   │   └── payment-service/
│   │       └── main.go              # Entry point
│   ├── internal/
│   │   ├── domain/                   # Payment entity, errors
│   │   ├── usecase/                  # Business logic
│   │   ├── repository/              # PaymentRepository port + PostgreSQL impl
│   │   ├── transport/http/           # Gin handlers, router
│   │   └── app/                      # Composition root (DI wiring)
│   └── migrations/                   # SQL schema
└── README.md
```
