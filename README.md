# Fuel Consumption Calculator

A Go-based service for calculating daily fuel consumption, earnings, and profits with PostgreSQL persistence.

## Features

- Calculate daily profit from fuel costs, earnings, and other expenses
- Track fuel cost percentage relative to earnings
- Store daily reports in PostgreSQL
- Retrieve recent fuel reports
- Rate limiting middleware
- CORS support

## Prerequisites

- Go 1.21+
- PostgreSQL database
- `DATABASE_URL` environment variable

## Setup

1. Clone the repository
2. Install dependencies:
   ```bash
   go mod download
   ```

3. Create `.env` file:
   ```
   DATABASE_URL=postgres://user:password@host:port/dbname?sslmode=require
   ```

4. Initialize database schema:
   ```bash
   go run ./cmd/initdb/main.go
   ```

## Running the Server

```bash
go run ./cmd/server/main.go
```

Or build and run:
```bash
go build -o server ./cmd/server
./server
```

The server starts on `http://localhost:8080`

## API Endpoints

### POST /api/calculate

Calculate daily fuel consumption and profit.

**Request:**
```json
{
  "fuel_cost": 150.00,
  "earnings": 250.00,
  "other_expenses": 30.00
}
```

**Response:**
```json
{
  "profit": 70,
  "fuel_percentage": 60,
  "status": "profit",
  "message": "Fuel cost was okay"
}
```

### GET /api/reports

Retrieve recent daily fuel reports.

**Query Parameters:**
- `limit` (optional): Number of reports to return (default: 7)

**Example:**
```bash
GET /api/reports?limit=7
```

**Response:**
```json
[
  {
    "date": "2026-01-18",
    "profit": 70.00,
    "fuel_percentage": 60
  }
]
```

## Database Schema

```sql
CREATE TABLE daily_reports (
    id SERIAL PRIMARY KEY,
    report_date DATE NOT NULL,
    fuel_cost NUMERIC(10,2) NOT NULL CHECK (fuel_cost >= 0),
    earnings NUMERIC(10,2) NOT NULL CHECK (earnings >= 0),
    other_expenses NUMERIC(10,2) NOT NULL DEFAULT 0 CHECK (other_expenses >= 0),
    profit NUMERIC(10,2) NOT NULL,
    fuel_percentage INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT now()
);
```

## Project Structure

```
Fuel_Consumption_Calculator/
├── cmd/
│   ├── server/
│   │   └── main.go          # Server entry point
│   └── initdb/
│       └── main.go          # Database schema initializer
├── internal/
│   ├── handler/
│   │   └── calculate.go     # HTTP handlers
│   ├── model/
│   │   ├── daily_report.go  # Data models
│   │   ├── request.go       # Request models
│   │   └── response.go      # Response models
│   ├── repository/
│   │   └── postgres.go      # Database repository
│   └── middleware/
│       └── ratelimit.go     # Rate limiting
├── .env                     # Environment variables (not in git)
├── .gitignore
├── go.mod
├── go.sum
└── schema.sql               # Database schema
```

## Dependencies

- `github.com/go-chi/chi/v5` - HTTP router
- `github.com/jackc/pgx/v5` - PostgreSQL driver
- `github.com/joho/godotenv` - Environment variable management

## License

MIT
