package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"subscription-service/internal/dateutil"
	"subscription-service/internal/dto"
	"subscription-service/internal/model"
	"subscription-service/internal/repository"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("subscription not found")
)

// SubscriptionRepository описывает контракт доступа к данным подписок.
type SubscriptionRepository interface {
	Create(ctx context.Context, sub model.Subscription) (model.Subscription, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.Subscription, error)
	List(ctx context.Context, filter repository.SubscriptionFilter) ([]model.Subscription, error)
	CalculateTotalCost(ctx context.Context, filter repository.TotalCostFilter) (int, error)
	Update(ctx context.Context, sub model.Subscription) (model.Subscription, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// SubscriptionService содержит бизнес-логику и не работает с SQL напрямую.
type SubscriptionService struct {
	repo SubscriptionRepository
}

// NewSubscriptionService создает сервис подписок.
func NewSubscriptionService(repo SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

// ListSubscriptionsFilter определяет фильтры для списка подписок.
type ListSubscriptionsFilter struct {
	UserID      *string
	ServiceName *string
	Limit       int
	Offset      int
}

// TotalCostFilter определяет входные параметры расчета общей стоимости.
type TotalCostFilter struct {
	From        string
	To          string
	UserID      *string
	ServiceName *string
}

func (s *SubscriptionService) Create(ctx context.Context, req dto.CreateSubscriptionRequest) (model.Subscription, error) {
	if err := req.Validate(); err != nil {
		return model.Subscription{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return model.Subscription{}, fmt.Errorf("%w: user_id must be valid uuid", ErrInvalidInput)
	}

	startDate, err := dateutil.ParseMonth(req.StartDate)
	if err != nil {
		return model.Subscription{}, fmt.Errorf("%w: start_date must be in MM-YYYY format", ErrInvalidInput)
	}

	var endDate *time.Time
	if req.EndDate != nil {
		parsedEndDate, parseErr := dateutil.ParseMonth(*req.EndDate)
		if parseErr != nil {
			return model.Subscription{}, fmt.Errorf("%w: end_date must be in MM-YYYY format", ErrInvalidInput)
		}
		endDate = &parsedEndDate
	}

	sub := model.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	created, err := s.repo.Create(ctx, sub)
	if err != nil {
		return model.Subscription{}, fmt.Errorf("create subscription: %w", err)
	}

	return created, nil
}

// GetByID возвращает подписку по строковому идентификатору.
func (s *SubscriptionService) GetByID(ctx context.Context, id string) (model.Subscription, error) {
	subscriptionID, err := uuid.Parse(id)
	if err != nil {
		return model.Subscription{}, fmt.Errorf("%w: id must be valid uuid", ErrInvalidInput)
	}

	sub, err := s.repo.GetByID(ctx, subscriptionID)
	if err != nil {
		if errors.Is(err, repository.ErrSubscriptionNotFound) {
			return model.Subscription{}, ErrNotFound
		}
		return model.Subscription{}, fmt.Errorf("get subscription by id: %w", err)
	}

	return sub, nil
}

// List возвращает список подписок по фильтру.
func (s *SubscriptionService) List(ctx context.Context, filter ListSubscriptionsFilter) ([]model.Subscription, error) {
	repoFilter := repository.SubscriptionFilter{
		ServiceName: filter.ServiceName,
		Limit:       filter.Limit,
		Offset:      filter.Offset,
	}

	if filter.UserID != nil {
		parsedUserID, err := uuid.Parse(*filter.UserID)
		if err != nil {
			return nil, fmt.Errorf("%w: user_id must be valid uuid", ErrInvalidInput)
		}
		repoFilter.UserID = &parsedUserID
	}

	subscriptions, err := s.repo.List(ctx, repoFilter)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}

	return subscriptions, nil
}

// Update обновляет переданные поля подписки по идентификатору.
func (s *SubscriptionService) Update(ctx context.Context, id string, req dto.UpdateSubscriptionRequest) (model.Subscription, error) {
	subscriptionID, err := uuid.Parse(id)
	if err != nil {
		return model.Subscription{}, fmt.Errorf("%w: id must be valid uuid", ErrInvalidInput)
	}

	if err = req.Validate(); err != nil {
		return model.Subscription{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	current, err := s.repo.GetByID(ctx, subscriptionID)
	if err != nil {
		if errors.Is(err, repository.ErrSubscriptionNotFound) {
			return model.Subscription{}, ErrNotFound
		}
		return model.Subscription{}, fmt.Errorf("get current subscription: %w", err)
	}

	if req.ServiceName != nil {
		current.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		current.Price = *req.Price
	}
	if req.StartDate != nil {
		startDate, parseErr := dateutil.ParseMonth(*req.StartDate)
		if parseErr != nil {
			return model.Subscription{}, fmt.Errorf("%w: start_date must be in MM-YYYY format", ErrInvalidInput)
		}
		current.StartDate = startDate
	}
	if req.EndDate != nil {
		endDate, parseErr := dateutil.ParseMonth(*req.EndDate)
		if parseErr != nil {
			return model.Subscription{}, fmt.Errorf("%w: end_date must be in MM-YYYY format", ErrInvalidInput)
		}
		current.EndDate = &endDate
	}

	if current.EndDate != nil && current.EndDate.Before(current.StartDate) {
		return model.Subscription{}, fmt.Errorf("%w: end_date must be greater than or equal to start_date", ErrInvalidInput)
	}

	updated, err := s.repo.Update(ctx, current)
	if err != nil {
		if errors.Is(err, repository.ErrSubscriptionNotFound) {
			return model.Subscription{}, ErrNotFound
		}
		return model.Subscription{}, fmt.Errorf("update subscription: %w", err)
	}

	return updated, nil
}

// Delete удаляет подписку по строковому идентификатору.
func (s *SubscriptionService) Delete(ctx context.Context, id string) error {
	subscriptionID, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("%w: id must be valid uuid", ErrInvalidInput)
	}

	if err = s.repo.Delete(ctx, subscriptionID); err != nil {
		if errors.Is(err, repository.ErrSubscriptionNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("delete subscription: %w", err)
	}

	return nil
}

// CalculateTotalCost рассчитывает суммарную стоимость подписок за период.
func (s *SubscriptionService) CalculateTotalCost(ctx context.Context, filter TotalCostFilter) (int, error) {
	if filter.From == "" {
		return 0, fmt.Errorf("%w: from is required", ErrInvalidInput)
	}
	if filter.To == "" {
		return 0, fmt.Errorf("%w: to is required", ErrInvalidInput)
	}

	fromDate, err := dateutil.ParseMonth(filter.From)
	if err != nil {
		return 0, fmt.Errorf("%w: from must be in MM-YYYY format", ErrInvalidInput)
	}

	toDate, err := dateutil.ParseMonth(filter.To)
	if err != nil {
		return 0, fmt.Errorf("%w: to must be in MM-YYYY format", ErrInvalidInput)
	}

	if toDate.Before(fromDate) {
		return 0, fmt.Errorf("%w: to must be greater than or equal to from", ErrInvalidInput)
	}

	repoFilter := repository.TotalCostFilter{
		From:        fromDate,
		To:          toDate,
		ServiceName: filter.ServiceName,
	}

	if filter.UserID != nil {
		userID, parseErr := uuid.Parse(*filter.UserID)
		if parseErr != nil {
			return 0, fmt.Errorf("%w: user_id must be valid uuid", ErrInvalidInput)
		}
		repoFilter.UserID = &userID
	}

	total, err := s.repo.CalculateTotalCost(ctx, repoFilter)
	if err != nil {
		return 0, fmt.Errorf("calculate total cost: %w", err)
	}

	return total, nil
}
