# Slice - Order Management System

A Go-based order management system with support for orders, refunds, and return orders.

## Features

- User management
- Order management (DRAFT, PLACED, CONFIRMED, PROCESSING, SHIPPED, DELIVERED, RETURNED, CANCELLED)
- Return order creation with automatic refund initiation
- Refund management (SUCCESS, FAILURE, PENDING)
- Event-driven architecture with orchestrators
- RESTful API with Swagger documentation
- PostgreSQL database with transaction support

## Tech Stack

- **Language**: Go 1.25
- **Database**: PostgreSQL
- **Web Framework**: Gorilla Mux
- **API Documentation**: Swagger (swaggo)
- **Architecture**: Layered (Handler → Service → Repository)

## Project Structure

```
slice/
├── cmd/
│   └── server/
│       └── main.go          # Application entry point
├── internal/
│   ├── handler/             # HTTP handlers
│   ├── service/             # Business logic
│   ├── repo/                # Data access layer
│   ├── models/              # Domain models
│   ├── events/              # Event dispatcher
│   └── orchestrator/        # Event orchestrators
├── migrations/               # Database migrations
└── docs/                     # Swagger documentation
```

## Setup

### Prerequisites

- Go 1.25 or higher
- PostgreSQL database
- Swag CLI for generating Swagger docs

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd slice
```

2. Install dependencies:
```bash
go mod download
```

3. Install Swag CLI (if not already installed):
```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

4. Set up database:
   - Create a PostgreSQL database named `slice`
   - Run migrations from the `migrations/` directory in order

5. Set environment variables (optional):
```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/slice?sslmode=disable"
export PORT="8080"
```

6. Generate Swagger documentation:
```bash
~/go/bin/swag init -g cmd/server/main.go -o docs
```

7. Run the application:
```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Users
- `POST /api/v1/users` - Create user
- `GET /api/v1/users/{id}` - Get user by ID

### Orders
- `POST /api/v1/orders/draft` - Create draft order
- `POST /api/v1/orders/payment-status` - Update payment status
- `POST /api/v1/orders/child` - Create child (return) order
- `GET /api/v1/orders/{id}` - Get order by ID
- `GET /api/v1/orders?user_id={user_id}` - Get orders by user ID

### Refunds
- `POST /api/v1/refunds/initiate` - Initiate refund
- `GET /api/v1/refunds/{id}` - Get refund by ID

### Documentation
- `GET /swagger/` - Swagger UI

## Database Schema

### Orders
- Supports two types: `DELIVERY` and `RETURN`
- Return orders have a `parent_order_id` referencing the original order
- Order states follow a defined state machine

### Refunds
- Linked to orders
- Status: `SUCCESS`, `FAILURE`, `PENDING`
- Amount validation against order amount

## Development

### Running Migrations

Run migrations in order:
1. `001_create_users.up.sql`
2. `002_create_orders.up.sql`
3. `003_add_refunds_and_order_type.up.sql`

### Regenerating Swagger Docs

```bash
~/go/bin/swag init -g cmd/server/main.go -o docs
```

## License

[Add your license here]

