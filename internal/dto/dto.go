package dto

// Пакет dto предназначен для структур запросов и ответов API.

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"subscription-service/internal/dateutil"
)

// CreateSubscriptionRequest описывает payload создания подписки.
type CreateSubscriptionRequest struct {
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date"`
}

// UpdateSubscriptionRequest описывает payload частичного обновления подписки.
type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name"`
	Price       *int    `json:"price"`
	StartDate   *string `json:"start_date"`
	EndDate     *string `json:"end_date"`
}

// SubscriptionResponse описывает объект подписки в ответе API.
type SubscriptionResponse struct {
	ID          string  `json:"id"`
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// ErrorResponse описывает формат ошибки API.
type ErrorResponse struct {
	Error string `json:"error"`
}

// TotalCostResponse содержит итоговую стоимость подписок за период.
type TotalCostResponse struct {
	Total int `json:"total"`
}

// HealthResponse содержит статус health-check endpoint.
type HealthResponse struct {
	Status string `json:"status"`
}

// Validate проверяет корректность полей запроса на создание подписки.
func (r CreateSubscriptionRequest) Validate() error {
	if strings.TrimSpace(r.ServiceName) == "" {
		return fmt.Errorf("service_name is required")
	}
	if r.Price < 0 {
		return fmt.Errorf("price must be greater than or equal to 0")
	}
	if _, err := uuid.Parse(r.UserID); err != nil {
		return fmt.Errorf("user_id must be valid uuid")
	}

	startDate, err := dateutil.ParseMonth(r.StartDate)
	if err != nil {
		return fmt.Errorf("start_date must be in MM-YYYY format")
	}

	if r.EndDate != nil {
		endDate, parseErr := dateutil.ParseMonth(*r.EndDate)
		if parseErr != nil {
			return fmt.Errorf("end_date must be in MM-YYYY format")
		}
		if endDate.Before(startDate) {
			return fmt.Errorf("end_date must be greater than or equal to start_date")
		}
	}

	return nil
}

// Validate проверяет корректность полей запроса на обновление подписки.
func (r UpdateSubscriptionRequest) Validate() error {
	if r.ServiceName != nil && strings.TrimSpace(*r.ServiceName) == "" {
		return fmt.Errorf("service_name must not be empty")
	}
	if r.Price != nil && *r.Price < 0 {
		return fmt.Errorf("price must be greater than or equal to 0")
	}

	var (
		startDate    time.Time
		endDate      time.Time
		hasStartDate bool
		hasEndDate   bool
	)

	if r.StartDate != nil {
		parsed, err := dateutil.ParseMonth(*r.StartDate)
		if err != nil {
			return fmt.Errorf("start_date must be in MM-YYYY format")
		}
		startDate = parsed
		hasStartDate = true
	}

	if r.EndDate != nil {
		parsed, err := dateutil.ParseMonth(*r.EndDate)
		if err != nil {
			return fmt.Errorf("end_date must be in MM-YYYY format")
		}
		endDate = parsed
		hasEndDate = true
	}

	if hasStartDate && hasEndDate && endDate.Before(startDate) {
		return fmt.Errorf("end_date must be greater than or equal to start_date")
	}

	return nil
}
