package handler

import (
	"context"

	"subscription-service/internal/dto"
	"subscription-service/internal/model"
	"subscription-service/internal/service"
)

type SubscriptionService interface {
	Create(ctx context.Context, req dto.CreateSubscriptionRequest) (model.Subscription, error)
	GetByID(ctx context.Context, id string) (model.Subscription, error)
	List(ctx context.Context, filter service.ListSubscriptionsFilter) ([]model.Subscription, error)
	CalculateTotalCost(ctx context.Context, filter service.TotalCostFilter) (int, error)
	Update(ctx context.Context, id string, req dto.UpdateSubscriptionRequest) (model.Subscription, error)
	Delete(ctx context.Context, id string) error
}
