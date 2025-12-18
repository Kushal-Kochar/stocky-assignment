package main

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"os/signal"
	"stocky/internal/config"
	"stocky/internal/database"
	"stocky/internal/handlers"
	"stocky/internal/services"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func main() {
	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.SetLevel(logrus.InfoLevel)

	cfg, err := config.Load()
	if err != nil {
		logrus.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		logrus.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		logrus.Fatalf("Failed to run migrations: %v", err)
	}

	priceService := services.NewPriceService()
	rewardService := services.NewRewardService(db, priceService)
	statsService := services.NewStatsService(db, priceService)

	handler := handlers.NewHandler(rewardService, statsService)

	router := gin.Default()
	router.Use(gin.Recovery())

	api := router.Group("/api/v1")
	{
		api.POST("/reward", handler.Reward)
		api.GET("/today-stocks/:userId", handler.GetTodayStocks)
		api.GET("/historical-inr/:userId", handler.GetHistoricalINR)
		api.GET("/stats/:userId", handler.GetStats)
		api.GET("/portfolio/:userId", handler.GetPortfolio)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go startPriceUpdater(ctx, db, priceService)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		logrus.Infof("Server starting on port %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutting down server...")
	cancel()

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logrus.Fatalf("Server forced to shutdown: %v", err)
	}

	logrus.Info("Server exited")
}

func startPriceUpdater(ctx context.Context, db *sql.DB, priceService *services.PriceService) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := services.UpdateAllPrices(db, priceService); err != nil {
				logrus.Errorf("Failed to update prices: %v", err)
			} else {
				logrus.Info("Prices updated successfully")
			}
		}
	}
}

