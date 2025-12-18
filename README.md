# Stocky Assignment

A Go-based REST API system for managing stock rewards and tracking user portfolios.

## Overview

Stocky allows users to earn shares of Indian stocks (RELIANCE, TCS, INFOSYS, etc.) as rewards. The system tracks all transactions in a double-entry ledger and updates stock prices hourly to calculate current portfolio values.

## Features

- Record stock rewards with automatic ledger entries
- Track daily stock holdings per user
- Calculate historical INR valuations
- Real-time portfolio statistics
- Hourly price updates for all stocks
- Duplicate event prevention
- Double-entry accounting system

## Tech Stack

- **Language**: Go 1.21+
- **Framework**: Gin
- **Database**: PostgreSQL
- **Logging**: Logrus

## Setup

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd stocky
```

2. Install dependencies:
```bash
go mod download
```

3. Create PostgreSQL database:
```sql
CREATE DATABASE assignment;
```

4. Create `.env` file (copy from `env.example`) with your database credentials:
```
DATABASE_URL=postgres://postgres:postgres@localhost:5432/assignment?sslmode=disable
PORT=8080
```

5. Run the application:
```bash
go run main.go
```

The server will start on port 8080 (or the port specified in `.env`).

## API Endpoints

### 1. POST /api/v1/reward
Record a stock reward for a user.

**Request Body:**
```json
{
  "user_id": "user123",
  "stock_symbol": "RELIANCE",
  "shares": 10.5,
  "rewarded_at": "2024-01-15T10:30:00Z",
  "event_id": "event_unique_123"
}
```

**Response:** 201 Created
```json
{
  "id": 1,
  "user_id": "user123",
  "stock_symbol": "RELIANCE",
  "shares": 10.5,
  "rewarded_at": "2024-01-15T10:30:00Z",
  "event_id": "event_unique_123"
}
```

### 2. GET /api/v1/today-stocks/{userId}
Get all stock rewards for a user for today.

**Response:** 200 OK
```json
[
  {
    "stock_symbol": "RELIANCE",
    "shares": 10.5
  },
  {
    "stock_symbol": "TCS",
    "shares": 5.0
  }
]
```

### 3. GET /api/v1/historical-inr/{userId}
Get historical INR valuations for a user (up to yesterday).

**Response:** 200 OK
```json
[
  {
    "date": "2024-01-14",
    "inr_value": 52500.50
  },
  {
    "date": "2024-01-13",
    "inr_value": 51000.00
  }
]
```

### 4. GET /api/v1/stats/{userId}
Get statistics for a user including today's shares and current portfolio value.

**Response:** 200 OK
```json
{
  "today_shares": {
    "RELIANCE": 10.5,
    "TCS": 5.0
  },
  "current_portfolio_value": 55000.75
}
```

### 5. GET /api/v1/portfolio/{userId}
Get detailed portfolio holdings with current prices and values.

**Response:** 200 OK
```json
{
  "holdings": [
    {
      "stock_symbol": "RELIANCE",
      "shares": 10.5,
      "current_price": 2500.00,
      "current_value": 26250.00
    },
    {
      "stock_symbol": "TCS",
      "shares": 5.0,
      "current_price": 3500.00,
      "current_value": 17500.00
    }
  ],
  "total_value": 43750.00
}
```

## Database Schema

### Tables

1. **rewards**: Stores all stock reward events
   - id (SERIAL PRIMARY KEY)
   - user_id (VARCHAR)
   - stock_symbol (VARCHAR)
   - shares (NUMERIC(18, 6))
   - rewarded_at (TIMESTAMP)
   - event_id (VARCHAR UNIQUE)
   - created_at (TIMESTAMP)

2. **ledger**: Double-entry accounting ledger
   - id (SERIAL PRIMARY KEY)
   - transaction_type (VARCHAR) - STOCK_CREDIT, CASH_DEBIT, FEE_DEBIT
   - stock_symbol (VARCHAR, nullable)
   - shares (NUMERIC(18, 6), nullable)
   - inr_amount (NUMERIC(18, 4), nullable)
   - fee_type (VARCHAR, nullable) - BROKERAGE, STT, GST, OTHER
   - reward_id (INTEGER, references rewards)
   - created_at (TIMESTAMP)

3. **stock_prices**: Current stock prices
   - id (SERIAL PRIMARY KEY)
   - stock_symbol (VARCHAR UNIQUE)
   - price (NUMERIC(18, 4))
   - updated_at (TIMESTAMP)

4. **daily_valuations**: Historical daily portfolio valuations
   - id (SERIAL PRIMARY KEY)
   - user_id (VARCHAR)
   - valuation_date (DATE)
   - total_inr_value (NUMERIC(18, 4))
   - created_at (TIMESTAMP)
   - UNIQUE(user_id, valuation_date)

## Edge Cases Handled

1. **Duplicate Events**: Event IDs are unique. Attempting to create a reward with an existing event_id returns a 409 Conflict error.

2. **Price API Downtime**: If price fetching fails, the system logs a warning and continues with the last known price or 0.0, preventing service disruption.

3. **Rounding Errors**: Uses NUMERIC types (18,6 for shares, 18,4 for INR) to maintain precision and avoid floating-point rounding issues.

4. **Missing Prices**: When calculating portfolio values, if a stock price cannot be fetched, it's logged and skipped rather than failing the entire request.

5. **Hourly Updates**: Price updates run every hour in a background goroutine. If an update fails, it logs the error and continues.

6. **Historical Data**: Daily valuations are calculated for yesterday's date to ensure complete data before valuation.

## Fee Calculation

When a reward is created, the system calculates:
- **Brokerage**: 0.1% of total cost
- **STT (Securities Transaction Tax)**: 0.025% of total cost
- **GST**: 18% of brokerage
- **Other Fees**: 0.01% of total cost

All fees are recorded in the ledger as separate FEE_DEBIT entries.

## Project Structure

```
stocky/
├── main.go
├── go.mod
├── go.sum
├── .env
├── README.md
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── database/
│   │   └── database.go
│   ├── handlers/
│   │   └── handlers.go
│   ├── models/
│   │   └── models.go
│   └── services/
│       ├── price_service.go
│       ├── reward_service.go
│       └── stats_service.go
└── postman_collection.json
```

## Testing

Use the provided Postman collection to test all endpoints. Import `postman_collection.json` into Postman.

## Notes

- Stock prices are generated randomly with a ±5% variation from base prices for demonstration purposes.
- The system uses transactions to ensure data consistency when creating rewards.
- All timestamps are stored in UTC.
- The hourly price updater runs in a separate goroutine and updates prices for all stocks that have been rewarded.

