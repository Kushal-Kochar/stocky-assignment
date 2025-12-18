package services

import (
	"database/sql"
	"fmt"
	"stocky/internal/models"
	"time"

	"github.com/sirupsen/logrus"
)

type StatsService struct {
	db           *sql.DB
	priceService *PriceService
}

func NewStatsService(db *sql.DB, priceService *PriceService) *StatsService {
	return &StatsService{
		db:           db,
		priceService: priceService,
	}
}

func (ss *StatsService) GetStats(userID string) (*models.StatsResponse, error) {
	today := time.Now().Format("2006-01-02")

	rows, err := ss.db.Query(
		`SELECT stock_symbol, SUM(shares) as total_shares
		 FROM rewards
		 WHERE user_id = $1 AND DATE(rewarded_at) = $2
		 GROUP BY stock_symbol`,
		userID, today,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query today shares: %w", err)
	}
	defer rows.Close()

	todayShares := make(map[string]float64)
	for rows.Next() {
		var symbol string
		var shares float64
		if err := rows.Scan(&symbol, &shares); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		todayShares[symbol] = shares
	}

	allRows, err := ss.db.Query(
		`SELECT stock_symbol, SUM(shares) as total_shares
		 FROM rewards
		 WHERE user_id = $1
		 GROUP BY stock_symbol`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query all holdings: %w", err)
	}
	defer allRows.Close()

	totalValue := 0.0
	for allRows.Next() {
		var symbol string
		var shares float64
		if err := allRows.Scan(&symbol, &shares); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		price, err := ss.priceService.GetPrice(symbol)
		if err != nil {
			logrus.Warnf("Failed to get price for %s: %v", symbol, err)
			continue
		}

		totalValue += price * shares
	}

	return &models.StatsResponse{
		TodayShares:          todayShares,
		CurrentPortfolioValue: totalValue,
	}, nil
}

func (ss *StatsService) GetPortfolio(userID string) (*models.PortfolioResponse, error) {
	rows, err := ss.db.Query(
		`SELECT stock_symbol, SUM(shares) as total_shares
		 FROM rewards
		 WHERE user_id = $1
		 GROUP BY stock_symbol`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query portfolio: %w", err)
	}
	defer rows.Close()

	var holdings []models.PortfolioHolding
	totalValue := 0.0

	for rows.Next() {
		var holding models.PortfolioHolding
		if err := rows.Scan(&holding.StockSymbol, &holding.Shares); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		price, err := ss.priceService.GetPrice(holding.StockSymbol)
		if err != nil {
			logrus.Warnf("Failed to get price for %s: %v", holding.StockSymbol, err)
			price = 0.0
		}

		holding.CurrentPrice = price
		holding.CurrentValue = price * holding.Shares
		totalValue += holding.CurrentValue

		holdings = append(holdings, holding)
	}

	return &models.PortfolioResponse{
		Holdings:   holdings,
		TotalValue: totalValue,
	}, nil
}

func UpdateAllPrices(db *sql.DB, priceService *PriceService) error {
	rows, err := db.Query(`SELECT DISTINCT stock_symbol FROM rewards`)
	if err != nil {
		return fmt.Errorf("failed to get stock symbols: %w", err)
	}
	defer rows.Close()

	var symbols []string
	for rows.Next() {
		var symbol string
		if err := rows.Scan(&symbol); err != nil {
			return fmt.Errorf("failed to scan symbol: %w", err)
		}
		symbols = append(symbols, symbol)
	}

	for _, symbol := range symbols {
		price, err := priceService.GetPrice(symbol)
		if err != nil {
			logrus.Warnf("Failed to get price for %s: %v", symbol, err)
			continue
		}

		_, err = db.Exec(
			`INSERT INTO stock_prices (stock_symbol, price, updated_at)
			 VALUES ($1, $2, $3)
			 ON CONFLICT (stock_symbol) DO UPDATE SET price = $2, updated_at = $3`,
			symbol, price, time.Now(),
		)
		if err != nil {
			logrus.Errorf("Failed to update price for %s: %v", symbol, err)
			continue
		}
	}

	if err := calculateDailyValuations(db, priceService); err != nil {
		logrus.Errorf("Failed to calculate daily valuations: %v", err)
	}

	return nil
}

func calculateDailyValuations(db *sql.DB, priceService *PriceService) error {
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	rows, err := db.Query(
		`SELECT DISTINCT user_id FROM rewards WHERE DATE(rewarded_at) <= $1`,
		yesterday,
	)
	if err != nil {
		return fmt.Errorf("failed to get users: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			continue
		}

		holdingsRows, err := db.Query(
			`SELECT stock_symbol, SUM(shares) as total_shares
			 FROM rewards
			 WHERE user_id = $1 AND DATE(rewarded_at) <= $2
			 GROUP BY stock_symbol`,
			userID, yesterday,
		)
		if err != nil {
			continue
		}

		totalValue := 0.0
		for holdingsRows.Next() {
			var symbol string
			var shares float64
			if err := holdingsRows.Scan(&symbol, &shares); err != nil {
				continue
			}

			price, err := priceService.GetPrice(symbol)
			if err != nil {
				continue
			}

			totalValue += price * shares
		}
		holdingsRows.Close()

		_, err = db.Exec(
			`INSERT INTO daily_valuations (user_id, valuation_date, total_inr_value)
			 VALUES ($1, $2, $3)
			 ON CONFLICT (user_id, valuation_date) DO UPDATE SET total_inr_value = $3`,
			userID, yesterday, totalValue,
		)
		if err != nil {
			logrus.Warnf("Failed to save valuation for user %s: %v", userID, err)
		}
	}

	return nil
}

