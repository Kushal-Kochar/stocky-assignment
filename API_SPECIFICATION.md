# API Specification

## Base URL
```
http://localhost:8080/api/v1
```

## Endpoints

### 1. Create Reward
**POST** `/reward`

Records a stock reward for a user and creates corresponding ledger entries.

#### Request Body
```json
{
  "user_id": "string (required)",
  "stock_symbol": "string (required)",
  "shares": "number (required, > 0)",
  "rewarded_at": "ISO 8601 timestamp (optional, defaults to current time)",
  "event_id": "string (required, must be unique)"
}
```

#### Response: 201 Created
```json
{
  "id": 1,
  "user_id": "user123",
  "stock_symbol": "RELIANCE",
  "shares": 10.5,
  "rewarded_at": "2024-01-15T10:30:00Z",
  "event_id": "event_001",
  "created_at": "2024-01-15T10:30:00Z"
}
```

#### Error Responses
- **400 Bad Request**: Invalid request body or validation errors
- **409 Conflict**: Duplicate event_id
- **500 Internal Server Error**: Server error

---

### 2. Get Today's Stocks
**GET** `/today-stocks/{userId}`

Returns all stock rewards for the user for today, grouped by stock symbol.

#### Path Parameters
- `userId` (string, required): User identifier

#### Response: 200 OK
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

#### Error Responses
- **400 Bad Request**: Missing user_id
- **500 Internal Server Error**: Server error

---

### 3. Get Historical INR
**GET** `/historical-inr/{userId}`

Returns historical INR valuations for the user (up to yesterday).

#### Path Parameters
- `userId` (string, required): User identifier

#### Response: 200 OK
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

#### Error Responses
- **400 Bad Request**: Missing user_id
- **500 Internal Server Error**: Server error

---

### 4. Get Stats
**GET** `/stats/{userId}`

Returns statistics including today's shares and current portfolio value.

#### Path Parameters
- `userId` (string, required): User identifier

#### Response: 200 OK
```json
{
  "today_shares": {
    "RELIANCE": 10.5,
    "TCS": 5.0
  },
  "current_portfolio_value": 55000.75
}
```

#### Error Responses
- **400 Bad Request**: Missing user_id
- **500 Internal Server Error**: Server error

---

### 5. Get Portfolio
**GET** `/portfolio/{userId}`

Returns detailed portfolio holdings with current prices and values.

#### Path Parameters
- `userId` (string, required): User identifier

#### Response: 200 OK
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

#### Error Responses
- **400 Bad Request**: Missing user_id
- **500 Internal Server Error**: Server error

---

## Data Types

- **Shares**: NUMERIC(18, 6) - Supports fractional shares with 6 decimal places
- **INR Amounts**: NUMERIC(18, 4) - Currency values with 4 decimal places
- **Timestamps**: ISO 8601 format (UTC)

## Notes

- All timestamps are in UTC
- Stock symbols are case-sensitive
- Event IDs must be unique across all rewards
- Portfolio values are calculated using current stock prices fetched hourly

