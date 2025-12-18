package services

import (
	"database/sql"
	"errors"
	"fmt"
	"stocky/internal/models"
	"time"

	"github.com/sirupsen/logrus"
)

type RewardService struct {
	db            *sql.DB
	priceService  *PriceService
}

func NewRewardService(db *sql.DB, priceService *PriceService) *RewardService {
	return &RewardService{
		db:           db,
		priceService: priceService,
	}
}

func (rs *RewardService) CreateReward(req models.RewardRequest) (*models.Reward, error) {
	tx, err := rs.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var existingID int
	err = tx.QueryRow("SELECT id FROM rewards WHERE event_id = $1", req.EventID).Scan(&existingID)
	if err == nil {
		return nil, errors.New("duplicate event_id: reward already exists")
	} else if err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to check duplicate: %w", err)
	}

	if req.RewardedAt.IsZero() {
		req.RewardedAt = time.Now()
	}

	price, err := rs.priceService.GetPrice(req.StockSymbol)
	if err != nil {
		return nil, fmt.Errorf("failed to get stock price: %w", err)
	}

	var rewardID int
	err = tx.QueryRow(
		`INSERT INTO rewards (user_id, stock_symbol, shares, rewarded_at, event_id)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		req.UserID, req.StockSymbol, req.Shares, req.RewardedAt, req.EventID,
	).Scan(&rewardID)
	if err != nil {
		return nil, fmt.Errorf("failed to insert reward: %w", err)
	}

	totalCost := price * req.Shares
	brokerage := totalCost * 0.001
	stt := totalCost * 0.00025
	gst := brokerage * 0.18
	otherFees := totalCost * 0.0001
	totalFees := brokerage + stt + gst + otherFees

	_, err = tx.Exec(
		`INSERT INTO ledger (transaction_type, stock_symbol, shares, inr_amount, fee_type, reward_id)
		 VALUES 
		 ('STOCK_CREDIT', $1, $2, NULL, NULL, $3),
		 ('CASH_DEBIT', NULL, NULL, $4, NULL, $3),
		 ('FEE_DEBIT', NULL, NULL, $5, 'BROKERAGE', $3),
		 ('FEE_DEBIT', NULL, NULL, $6, 'STT', $3),
		 ('FEE_DEBIT', NULL, NULL, $7, 'GST', $3),
		 ('FEE_DEBIT', NULL, NULL, $8, 'OTHER', $3)`,
		req.StockSymbol, req.Shares, totalCost, brokerage, stt, gst, otherFees, rewardID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert ledger entries: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	logrus.Infof("Reward created: user=%s, stock=%s, shares=%.6f", req.UserID, req.StockSymbol, req.Shares)

	return &models.Reward{
		ID:          rewardID,
		UserID:      req.UserID,
		StockSymbol: req.StockSymbol,
		Shares:      req.Shares,
		RewardedAt:  req.RewardedAt,
		EventID:     req.EventID,
	}, nil
}

func (rs *RewardService) GetTodayStocks(userID string) ([]models.TodayStock, error) {
	today := time.Now().Format("2006-01-02")
	
	rows, err := rs.db.Query(
		`SELECT stock_symbol, SUM(shares) as total_shares
		 FROM rewards
		 WHERE user_id = $1 AND DATE(rewarded_at) = $2
		 GROUP BY stock_symbol`,
		userID, today,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query today stocks: %w", err)
	}
	defer rows.Close()

	var stocks []models.TodayStock
	for rows.Next() {
		var stock models.TodayStock
		if err := rows.Scan(&stock.StockSymbol, &stock.Shares); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		stocks = append(stocks, stock)
	}

	return stocks, nil
}

func (rs *RewardService) GetHistoricalINR(userID string) ([]models.HistoricalINR, error) {
	rows, err := rs.db.Query(
		`SELECT valuation_date, total_inr_value
		 FROM daily_valuations
		 WHERE user_id = $1 AND valuation_date < CURRENT_DATE
		 ORDER BY valuation_date DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query historical INR: %w", err)
	}
	defer rows.Close()

	var history []models.HistoricalINR
	for rows.Next() {
		var h models.HistoricalINR
		var date time.Time
		if err := rows.Scan(&date, &h.INRValue); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		h.Date = date.Format("2006-01-02")
		history = append(history, h)
	}

	return history, nil
}

