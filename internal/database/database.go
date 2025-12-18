package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

func Connect(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logrus.Info("Database connection established")
	return db, nil
}

func Migrate(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS rewards (
			id SERIAL PRIMARY KEY,
			user_id VARCHAR(255) NOT NULL,
			stock_symbol VARCHAR(50) NOT NULL,
			shares NUMERIC(18, 6) NOT NULL,
			rewarded_at TIMESTAMP NOT NULL,
			event_id VARCHAR(255) UNIQUE NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_rewards_user_id ON rewards(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_rewards_rewarded_at ON rewards(rewarded_at)`,
		`CREATE INDEX IF NOT EXISTS idx_rewards_event_id ON rewards(event_id)`,

		`CREATE TABLE IF NOT EXISTS ledger (
			id SERIAL PRIMARY KEY,
			transaction_type VARCHAR(50) NOT NULL,
			stock_symbol VARCHAR(50),
			shares NUMERIC(18, 6),
			inr_amount NUMERIC(18, 4),
			fee_type VARCHAR(50),
			reward_id INTEGER REFERENCES rewards(id),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ledger_reward_id ON ledger(reward_id)`,

		`CREATE TABLE IF NOT EXISTS stock_prices (
			id SERIAL PRIMARY KEY,
			stock_symbol VARCHAR(50) UNIQUE NOT NULL,
			price NUMERIC(18, 4) NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_stock_prices_symbol ON stock_prices(stock_symbol)`,

		`CREATE TABLE IF NOT EXISTS daily_valuations (
			id SERIAL PRIMARY KEY,
			user_id VARCHAR(255) NOT NULL,
			valuation_date DATE NOT NULL,
			total_inr_value NUMERIC(18, 4) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(user_id, valuation_date)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_daily_valuations_user_date ON daily_valuations(user_id, valuation_date)`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	logrus.Info("Database migrations completed")
	return nil
}

