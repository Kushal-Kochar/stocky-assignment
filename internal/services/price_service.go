package services

import (
	"math/rand"
	"time"
)

type PriceService struct {
	prices map[string]float64
}

func NewPriceService() *PriceService {
	ps := &PriceService{
		prices: make(map[string]float64),
	}
	ps.initializePrices()
	return ps
}

func (ps *PriceService) initializePrices() {
	basePrices := map[string]float64{
		"RELIANCE": 2500.0,
		"TCS":      3500.0,
		"INFOSYS":  1500.0,
	}

	for symbol, base := range basePrices {
		ps.prices[symbol] = base
	}
}

func (ps *PriceService) GetPrice(symbol string) (float64, error) {
	if price, exists := ps.prices[symbol]; exists {
		rand.Seed(time.Now().UnixNano())
		variation := (rand.Float64() - 0.5) * 0.1
		return price * (1 + variation), nil
	}

	rand.Seed(time.Now().UnixNano())
	basePrice := 1000.0 + rand.Float64()*5000.0
	ps.prices[symbol] = basePrice
	return basePrice, nil
}

func (ps *PriceService) GetAllPrices() (map[string]float64, error) {
	result := make(map[string]float64)
	for symbol := range ps.prices {
		price, err := ps.GetPrice(symbol)
		if err != nil {
			return nil, err
		}
		result[symbol] = price
	}
	return result, nil
}

