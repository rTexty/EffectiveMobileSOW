package handlers

import (
	"effmob/internal/models"
	"effmob/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type SubscriptionHandler struct {
	service *service.SubscriptionService
}

func NewSubscriptionHandler() *SubscriptionHandler {
	return &SubscriptionHandler{
		service: service.NewSubscriptionService(),
	}
}

func (h *SubscriptionHandler) CreateSubscription(c *gin.Context) {
	var req models.CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logrus.WithError(err).Error("Failed to bind JSON")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	subscription, err := h.service.CreateSubscription(req)
	if err != nil {
		logrus.WithError(err).Error("Failed to create subscription")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	logrus.WithField("subscription_id", subscription.ID).Info("Subscription created successfully")
	c.JSON(http.StatusCreated, subscription)
}

func (h *SubscriptionHandler) GetSubscriptions(c *gin.Context) {
	userID := c.Query("user_id")
	serviceName := c.Query("service_name")
	
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	var userIDPtr, serviceNamePtr *string
	if userID != "" {
		userIDPtr = &userID
	}
	if serviceName != "" {
		serviceNamePtr = &serviceName
	}

	subscriptions, err := h.service.GetSubscriptions(userIDPtr, serviceNamePtr, limit, offset)
	if err != nil {
		logrus.WithError(err).Error("Failed to get subscriptions")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	logrus.WithField("count", len(subscriptions)).Info("Retrieved subscriptions")
	c.JSON(http.StatusOK, subscriptions)
}

func (h *SubscriptionHandler) GetSubscriptionByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid subscription ID"})
		return
	}

	subscription, err := h.service.GetSubscriptionByID(uint(id))
	if err != nil {
		logrus.WithError(err).Error("Failed to get subscription")
		c.JSON(http.StatusNotFound, gin.H{"error": "Subscription not found"})
		return
	}

	logrus.WithField("subscription_id", id).Info("Retrieved subscription")
	c.JSON(http.StatusOK, subscription)
}

func (h *SubscriptionHandler) UpdateSubscription(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid subscription ID"})
		return
	}

	var req models.UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logrus.WithError(err).Error("Failed to bind JSON")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	subscription, err := h.service.UpdateSubscription(uint(id), req)
	if err != nil {
		logrus.WithError(err).Error("Failed to update subscription")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	logrus.WithField("subscription_id", id).Info("Subscription updated successfully")
	c.JSON(http.StatusOK, subscription)
}

func (h *SubscriptionHandler) DeleteSubscription(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid subscription ID"})
		return
	}

	err = h.service.DeleteSubscription(uint(id))
	if err != nil {
		logrus.WithError(err).Error("Failed to delete subscription")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	logrus.WithField("subscription_id", id).Info("Subscription deleted successfully")
	c.JSON(http.StatusOK, gin.H{"message": "Subscription deleted successfully"})
}

func (h *SubscriptionHandler) CalculateCost(c *gin.Context) {
	var req models.CostRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		logrus.WithError(err).Error("Failed to bind query parameters")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	totalCost, err := h.service.CalculateCost(req)
	if err != nil {
		logrus.WithError(err).Error("Failed to calculate cost")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := models.CostResponse{TotalCost: totalCost}
	logrus.WithField("total_cost", totalCost).Info("Cost calculated successfully")
	c.JSON(http.StatusOK, response)
}