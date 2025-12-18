package handlers

import (
	"net/http"
	"stocky/internal/models"
	"stocky/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	rewardService *services.RewardService
	statsService  *services.StatsService
}

func NewHandler(rewardService *services.RewardService, statsService *services.StatsService) *Handler {
	return &Handler{
		rewardService: rewardService,
		statsService:  statsService,
	}
}

func (h *Handler) Reward(c *gin.Context) {
	var req models.RewardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reward, err := h.rewardService.CreateReward(req)
	if err != nil {
		if err.Error() == "duplicate event_id: reward already exists" {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		logrus.Errorf("Failed to create reward: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create reward"})
		return
	}

	c.JSON(http.StatusCreated, reward)
}

func (h *Handler) GetTodayStocks(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	stocks, err := h.rewardService.GetTodayStocks(userID)
	if err != nil {
		logrus.Errorf("Failed to get today stocks: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get today stocks"})
		return
	}

	c.JSON(http.StatusOK, stocks)
}

func (h *Handler) GetHistoricalINR(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	history, err := h.rewardService.GetHistoricalINR(userID)
	if err != nil {
		logrus.Errorf("Failed to get historical INR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get historical INR"})
		return
	}

	c.JSON(http.StatusOK, history)
}

func (h *Handler) GetStats(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	stats, err := h.statsService.GetStats(userID)
	if err != nil {
		logrus.Errorf("Failed to get stats: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stats"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *Handler) GetPortfolio(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	portfolio, err := h.statsService.GetPortfolio(userID)
	if err != nil {
		logrus.Errorf("Failed to get portfolio: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get portfolio"})
		return
	}

	c.JSON(http.StatusOK, portfolio)
}

