package models

import (
	"time"
)

type Subscription struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	ServiceName string    `json:"service_name" gorm:"not null" binding:"required"`
	Price       int       `json:"price" gorm:"not null" binding:"required,min=1"`
	UserID      string    `json:"user_id" gorm:"not null" binding:"required"`
	StartDate   string    `json:"start_date" gorm:"not null" binding:"required"`
	EndDate     *string   `json:"end_date,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateSubscriptionRequest struct {
	ServiceName string  `json:"service_name" binding:"required"`
	Price       int     `json:"price" binding:"required,min=1"`
	UserID      string  `json:"user_id" binding:"required"`
	StartDate   string  `json:"start_date" binding:"required"`
	EndDate     *string `json:"end_date,omitempty"`
}

type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name"`
	Price       *int    `json:"price" binding:"omitempty,min=1"`
	StartDate   *string `json:"start_date"`
	EndDate     *string `json:"end_date"`
}

type CostRequest struct {
	UserID      *string `form:"user_id"`
	ServiceName *string `form:"service_name"`
	StartDate   string  `form:"start_date" binding:"required"`
	EndDate     string  `form:"end_date" binding:"required"`
}

type CostResponse struct {
	TotalCost int `json:"total_cost"`
}