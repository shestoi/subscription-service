package dto

import (
	"time"

	"subscription-service/internal/dateutil"
	"subscription-service/internal/model"
)

// NewSubscriptionResponse маппит доменную модель подписки в DTO ответа API.
func NewSubscriptionResponse(sub model.Subscription) SubscriptionResponse {
	var endDate *string
	if sub.EndDate != nil {
		formatted := dateutil.FormatMonth(*sub.EndDate)
		endDate = &formatted
	}

	return SubscriptionResponse{
		ID:          sub.ID.String(),
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID.String(),
		StartDate:   dateutil.FormatMonth(sub.StartDate.UTC()),
		EndDate:     endDate,
		CreatedAt:   sub.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   sub.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
