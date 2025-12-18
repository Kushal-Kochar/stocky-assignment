package models

import (
	"time"
)

type Reward struct {
	ID          int       `json:"id"`
	UserID      string    `json:"user_id"`
	StockSymbol string    `json:"stock_symbol"`
	Shares      float64   `json:"shares"`
	RewardedAt  time.Time `json:"rewarded_at"`
	EventID     string    `json:"event_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type LedgerEntry struct {
	ID              int       `json:"id"`
	TransactionType string    `json:"transaction_type"`
	StockSymbol     *string   `json:"stock_symbol"`
	Shares          *float64  `json:"shares"`
	INRAmount       *float64  `json:"inr_amount"`
	FeeType         *string   `json:"fee_type"`
	RewardID        *int      `json:"reward_id"`
	CreatedAt       time.Time `json:"created_at"`
}

type StockPrice struct {
	StockSymbol string    `json:"stock_symbol"`
	Price       float64   `json:"price"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type DailyValuation struct {
	ID            int       `json:"id"`
	UserID        string    `json:"user_id"`
	ValuationDate time.Time `json:"valuation_date"`
	TotalINRValue float64   `json:"total_inr_value"`
	CreatedAt     time.Time `json:"created_at"`
}

type RewardRequest struct {
	UserID      string    `json:"user_id" binding:"required"`
	StockSymbol string    `json:"stock_symbol" binding:"required"`
	Shares      float64   `json:"shares" binding:"required,gt=0"`
	RewardedAt  time.Time `json:"rewarded_at"`
	EventID     string    `json:"event_id" binding:"required"`
}

type TodayStock struct {
	StockSymbol string  `json:"stock_symbol"`
	Shares      float64 `json:"shares"`
}

type HistoricalINR struct {
	Date        string  `json:"date"`
	INRValue    float64 `json:"inr_value"`
}

type StatsResponse struct {
	TodayShares    map[string]float64 `json:"today_shares"`
	CurrentPortfolioValue float64     `json:"current_portfolio_value"`
}

type PortfolioResponse struct {
	Holdings []PortfolioHolding `json:"holdings"`
	TotalValue float64           `json:"total_value"`
}

type PortfolioHolding struct {
	StockSymbol string  `json:"stock_symbol"`
	Shares      float64 `json:"shares"`
	CurrentPrice float64 `json:"current_price"`
	CurrentValue float64 `json:"current_value"`
}

