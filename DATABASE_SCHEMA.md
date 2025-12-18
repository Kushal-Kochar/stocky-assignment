# Database Schema

## Overview

The database uses PostgreSQL with four main tables to support the stock rewards system and double-entry ledger accounting.

## Tables

### 1. rewards
Stores all stock reward events.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Auto-incrementing reward ID |
| user_id | VARCHAR(255) | NOT NULL | User identifier |
| stock_symbol | VARCHAR(50) | NOT NULL | Stock symbol (e.g., RELIANCE, TCS) |
| shares | NUMERIC(18, 6) | NOT NULL | Number of shares (supports fractional) |
| rewarded_at | TIMESTAMP | NOT NULL | When the reward was given |
| event_id | VARCHAR(255) | UNIQUE, NOT NULL | Unique event identifier (prevents duplicates) |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Record creation timestamp |

**Indexes:**
- `idx_rewards_user_id` on `user_id`
- `idx_rewards_rewarded_at` on `rewarded_at`
- `idx_rewards_event_id` on `event_id` (unique)

---

### 2. ledger
Double-entry accounting ledger tracking all financial transactions.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Auto-incrementing ledger entry ID |
| transaction_type | VARCHAR(50) | NOT NULL | Type: STOCK_CREDIT, CASH_DEBIT, FEE_DEBIT |
| stock_symbol | VARCHAR(50) | NULL | Stock symbol (for stock transactions) |
| shares | NUMERIC(18, 6) | NULL | Number of shares (for stock transactions) |
| inr_amount | NUMERIC(18, 4) | NULL | INR amount (for cash/fee transactions) |
| fee_type | VARCHAR(50) | NULL | Fee type: BROKERAGE, STT, GST, OTHER |
| reward_id | INTEGER | REFERENCES rewards(id) | Link to originating reward |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Entry creation timestamp |

**Indexes:**
- `idx_ledger_reward_id` on `reward_id`

**Transaction Types:**
- `STOCK_CREDIT`: Stock units credited to user
- `CASH_DEBIT`: Cash outflow for purchasing stocks
- `FEE_DEBIT`: Fees incurred (brokerage, STT, GST, etc.)

---

### 3. stock_prices
Current stock prices updated hourly.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Auto-incrementing price ID |
| stock_symbol | VARCHAR(50) | UNIQUE, NOT NULL | Stock symbol |
| price | NUMERIC(18, 4) | NOT NULL | Current price in INR |
| updated_at | TIMESTAMP | NOT NULL | Last update timestamp |

**Indexes:**
- `idx_stock_prices_symbol` on `stock_symbol` (unique)

---

### 4. daily_valuations
Historical daily portfolio valuations (calculated for previous days).

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Auto-incrementing valuation ID |
| user_id | VARCHAR(255) | NOT NULL | User identifier |
| valuation_date | DATE | NOT NULL | Date of valuation |
| total_inr_value | NUMERIC(18, 4) | NOT NULL | Total portfolio value in INR |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Record creation timestamp |

**Indexes:**
- `idx_daily_valuations_user_date` on `(user_id, valuation_date)` (unique)

**Unique Constraint:**
- One valuation per user per day

---

## Relationships

```
rewards (1) ----< (many) ledger
```

Each reward can have multiple ledger entries:
- 1 STOCK_CREDIT entry
- 1 CASH_DEBIT entry
- Multiple FEE_DEBIT entries (one per fee type)

## Data Flow

### When a reward is created:

1. **rewards** table: Insert reward record
2. **ledger** table: Insert multiple entries:
   - STOCK_CREDIT: Stock units credited
   - CASH_DEBIT: Total cost of purchasing stocks
   - FEE_DEBIT entries: Brokerage, STT, GST, Other fees

### Hourly price update:

1. **stock_prices** table: Update or insert current prices for all stocks
2. **daily_valuations** table: Calculate and store yesterday's portfolio values for all users

## Precision

- **Shares**: NUMERIC(18, 6) - 18 total digits, 6 after decimal (supports fractional shares)
- **INR Amounts**: NUMERIC(18, 4) - 18 total digits, 4 after decimal (currency precision)

This ensures no rounding errors in financial calculations.

## Edge Case Handling

1. **Duplicate Events**: `event_id` UNIQUE constraint prevents duplicate rewards
2. **Missing Prices**: System handles missing stock prices gracefully
3. **Historical Data**: Daily valuations only calculated for complete days (yesterday and earlier)
4. **Concurrent Updates**: Database constraints ensure data integrity

