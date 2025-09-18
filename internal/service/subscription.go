package service

import (
	"effmob/internal/database"
	"effmob/internal/models"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type SubscriptionService struct{}

func NewSubscriptionService() *SubscriptionService {
	return &SubscriptionService{}
}

func (s *SubscriptionService) CreateSubscription(req models.CreateSubscriptionRequest) (*models.Subscription, error) {
	if err := validateDateFormat(req.StartDate); err != nil {
		return nil, err
	}

	if req.EndDate != nil {
		if err := validateDateFormat(*req.EndDate); err != nil {
			return nil, err
		}
	}

	subscription := models.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}

	if err := database.DB.Create(&subscription).Error; err != nil {
		return nil, err
	}

	return &subscription, nil
}

func (s *SubscriptionService) GetSubscriptions(userID, serviceName *string, limit, offset int) ([]models.Subscription, error) {
	var subscriptions []models.Subscription
	query := database.DB.Model(&models.Subscription{})

	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}

	if serviceName != nil {
		query = query.Where("service_name ILIKE ?", "%"+*serviceName+"%")
	}

	if err := query.Limit(limit).Offset(offset).Find(&subscriptions).Error; err != nil {
		return nil, err
	}

	return subscriptions, nil
}

func (s *SubscriptionService) GetSubscriptionByID(id uint) (*models.Subscription, error) {
	var subscription models.Subscription
	if err := database.DB.First(&subscription, id).Error; err != nil {
		return nil, err
	}
	return &subscription, nil
}

func (s *SubscriptionService) UpdateSubscription(id uint, req models.UpdateSubscriptionRequest) (*models.Subscription, error) {
	subscription, err := s.GetSubscriptionByID(id)
	if err != nil {
		return nil, err
	}

	if req.ServiceName != nil {
		subscription.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		subscription.Price = *req.Price
	}
	if req.StartDate != nil {
		if err := validateDateFormat(*req.StartDate); err != nil {
			return nil, err
		}
		subscription.StartDate = *req.StartDate
	}
	if req.EndDate != nil {
		if err := validateDateFormat(*req.EndDate); err != nil {
			return nil, err
		}
		subscription.EndDate = req.EndDate
	}

	if err := database.DB.Save(subscription).Error; err != nil {
		return nil, err
	}

	return subscription, nil
}

func (s *SubscriptionService) DeleteSubscription(id uint) error {
	return database.DB.Delete(&models.Subscription{}, id).Error
}

func (s *SubscriptionService) CalculateCost(req models.CostRequest) (int, error) {
	if err := validateDateFormat(req.StartDate); err != nil {
		return 0, err
	}
	if err := validateDateFormat(req.EndDate); err != nil {
		return 0, err
	}

	query := database.DB.Model(&models.Subscription{})

	if req.UserID != nil {
		query = query.Where("user_id = ?", *req.UserID)
	}

	if req.ServiceName != nil {
		query = query.Where("service_name ILIKE ?", "%"+*req.ServiceName+"%")
	}

	startMonth, startYear, err := parseDate(req.StartDate)
	if err != nil {
		return 0, err
	}

	endMonth, endYear, err := parseDate(req.EndDate)
	if err != nil {
		return 0, err
	}

	var subscriptions []models.Subscription
	if err := query.Find(&subscriptions).Error; err != nil {
		return 0, err
	}

	totalCost := 0
	for _, sub := range subscriptions {
		cost, err := calculateSubscriptionCost(sub, startMonth, startYear, endMonth, endYear)
		if err != nil {
			return 0, err
		}
		totalCost += cost
	}

	return totalCost, nil
}

func validateDateFormat(date string) error {
	matched, err := regexp.MatchString(`^\d{2}-\d{4}$`, date)
	if err != nil {
		return err
	}
	if !matched {
		return fmt.Errorf("invalid date format, expected MM-YYYY")
	}

	parts := strings.Split(date, "-")
	month, _ := strconv.Atoi(parts[0])
	if month < 1 || month > 12 {
		return fmt.Errorf("invalid month: %d", month)
	}

	return nil
}

func parseDate(date string) (int, int, error) {
	parts := strings.Split(date, "-")
	month, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, err
	}
	year, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, err
	}
	return month, year, nil
}

func calculateSubscriptionCost(sub models.Subscription, startMonth, startYear, endMonth, endYear int) (int, error) {
	subStartMonth, subStartYear, err := parseDate(sub.StartDate)
	if err != nil {
		return 0, err
	}

	var subEndMonth, subEndYear int
	if sub.EndDate != nil {
		subEndMonth, subEndYear, err = parseDate(*sub.EndDate)
		if err != nil {
			return 0, err
		}
	} else {
		subEndMonth = endMonth
		subEndYear = endYear
	}

	actualStartYear := max(startYear, subStartYear)
	actualStartMonth := startMonth
	if actualStartYear == subStartYear {
		actualStartMonth = max(startMonth, subStartMonth)
	} else if actualStartYear > subStartYear {
		actualStartMonth = startMonth
	}

	actualEndYear := min(endYear, subEndYear)
	actualEndMonth := endMonth
	if actualEndYear == subEndYear {
		actualEndMonth = min(endMonth, subEndMonth)
	} else if actualEndYear < subEndYear {
		actualEndMonth = endMonth
	}

	if actualStartYear > actualEndYear || (actualStartYear == actualEndYear && actualStartMonth > actualEndMonth) {
		return 0, nil
	}

	months := 0
	for year := actualStartYear; year <= actualEndYear; year++ {
		startM := 1
		endM := 12

		if year == actualStartYear {
			startM = actualStartMonth
		}
		if year == actualEndYear {
			endM = actualEndMonth
		}

		months += endM - startM + 1
	}

	return months * sub.Price, nil
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}