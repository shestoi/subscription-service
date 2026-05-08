package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"subscription-service/internal/dto"
	"subscription-service/internal/model"
	"subscription-service/internal/repository"
)

// fakeSubscriptionRepository - имитация репозитория подписок.
type fakeSubscriptionRepository struct {
	createFn             func(ctx context.Context, sub model.Subscription) (model.Subscription, error)
	getByIDFn            func(ctx context.Context, id uuid.UUID) (model.Subscription, error)
	listFn               func(ctx context.Context, filter repository.SubscriptionFilter) ([]model.Subscription, error)
	updateFn             func(ctx context.Context, sub model.Subscription) (model.Subscription, error)
	deleteFn             func(ctx context.Context, id uuid.UUID) error
	calculateTotalCostFn func(ctx context.Context, filter repository.TotalCostFilter) (int, error)
}

func (f *fakeSubscriptionRepository) Create(ctx context.Context, sub model.Subscription) (model.Subscription, error) {
	if f.createFn != nil {
		return f.createFn(ctx, sub)
	}
	if sub.ID == uuid.Nil {
		sub.ID = uuid.New()
	}
	return sub, nil
}

func (f *fakeSubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (model.Subscription, error) {
	if f.getByIDFn != nil {
		return f.getByIDFn(ctx, id)
	}
	return model.Subscription{}, repository.ErrSubscriptionNotFound
}

func (f *fakeSubscriptionRepository) List(ctx context.Context, filter repository.SubscriptionFilter) ([]model.Subscription, error) {
	if f.listFn != nil {
		return f.listFn(ctx, filter)
	}
	return nil, nil
}

func (f *fakeSubscriptionRepository) CalculateTotalCost(ctx context.Context, filter repository.TotalCostFilter) (int, error) {
	if f.calculateTotalCostFn != nil {
		return f.calculateTotalCostFn(ctx, filter)
	}
	return 0, nil
}

func (f *fakeSubscriptionRepository) Update(ctx context.Context, sub model.Subscription) (model.Subscription, error) {
	if f.updateFn != nil {
		return f.updateFn(ctx, sub)
	}
	return model.Subscription{}, nil
}

func (f *fakeSubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if f.deleteFn != nil {
		return f.deleteFn(ctx, id)
	}
	return nil
}

func TestSubscriptionService_Create(t *testing.T) {
	validReq := dto.CreateSubscriptionRequest{
		ServiceName: "Yandex Plus",
		Price:       400,
		UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		StartDate:   "07-2025",
	}

	tests := []struct {
		name        string
		req         dto.CreateSubscriptionRequest
		repo        *fakeSubscriptionRepository
		wantErr     error
		checkResult func(t *testing.T, got model.Subscription)
	}{
		{
			name: "successful create",
			req:  validReq,
			repo: func() *fakeSubscriptionRepository {
				var captured model.Subscription
				return &fakeSubscriptionRepository{
					createFn: func(_ context.Context, sub model.Subscription) (model.Subscription, error) {
						captured = sub
						sub.ID = uuid.New()
						require.Equal(t, validReq.UserID, captured.UserID.String())
						require.Equal(t, "07-2025", captured.StartDate.Format("01-2006"))
						return sub, nil
					},
				}
			}(),
			checkResult: func(t *testing.T, got model.Subscription) {
				require.Equal(t, validReq.ServiceName, got.ServiceName)
				require.Equal(t, validReq.Price, got.Price)
				require.NotEqual(t, uuid.Nil, got.ID)
			},
		},
		{
			name: "invalid uuid",
			req: dto.CreateSubscriptionRequest{
				ServiceName: "Yandex Plus",
				Price:       400,
				UserID:      "bad-uuid",
				StartDate:   "07-2025",
			},
			repo:    &fakeSubscriptionRepository{},
			wantErr: ErrInvalidInput,
		},
		{
			name: "invalid date format",
			req: dto.CreateSubscriptionRequest{
				ServiceName: "Yandex Plus",
				Price:       400,
				UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
				StartDate:   "2025-07",
			},
			repo:    &fakeSubscriptionRepository{},
			wantErr: ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewSubscriptionService(tt.repo)
			got, err := svc.Create(context.Background(), tt.req)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}

			require.NoError(t, err)
			if tt.checkResult != nil {
				tt.checkResult(t, got)
			}
		})
	}
}

func TestSubscriptionService_GetByID(t *testing.T) {
	existingID := uuid.New()

	tests := []struct {
		name        string
		id          string
		repo        *fakeSubscriptionRepository
		wantErr     error
		checkResult func(t *testing.T, got model.Subscription)
	}{
		{
			name: "successful get",
			id:   existingID.String(),
			repo: &fakeSubscriptionRepository{
				getByIDFn: func(_ context.Context, id uuid.UUID) (model.Subscription, error) {
					return model.Subscription{ID: id, ServiceName: "Netflix"}, nil
				},
			},
			checkResult: func(t *testing.T, got model.Subscription) {
				require.Equal(t, existingID, got.ID)
				require.Equal(t, "Netflix", got.ServiceName)
			},
		},
		{
			name:    "invalid uuid",
			id:      "bad-id",
			repo:    &fakeSubscriptionRepository{},
			wantErr: ErrInvalidInput,
		},
		{
			name: "not found",
			id:   uuid.New().String(),
			repo: &fakeSubscriptionRepository{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (model.Subscription, error) {
					return model.Subscription{}, repository.ErrSubscriptionNotFound
				},
			},
			wantErr: ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewSubscriptionService(tt.repo)
			got, err := svc.GetByID(context.Background(), tt.id)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}

			require.NoError(t, err)
			if tt.checkResult != nil {
				tt.checkResult(t, got)
			}
		})
	}
}

func TestSubscriptionService_CalculateTotalCost(t *testing.T) {
	userID := "60601fee-2bf1-4721-ae6f-7636e79a0cba"
	serviceName := "Yandex Plus"

	tests := []struct {
		name        string
		filter      TotalCostFilter
		repo        *fakeSubscriptionRepository
		wantErr     error
		checkResult func(t *testing.T, got int)
	}{
		{
			name: "successful calculation",
			filter: TotalCostFilter{
				From:        "07-2025",
				To:          "12-2025",
				UserID:      &userID,
				ServiceName: &serviceName,
			},
			repo: &fakeSubscriptionRepository{
				calculateTotalCostFn: func(_ context.Context, filter repository.TotalCostFilter) (int, error) {
					require.Equal(t, "07-2025", filter.From.Format("01-2006"))
					require.Equal(t, "12-2025", filter.To.Format("01-2006"))
					require.NotNil(t, filter.UserID)
					require.NotNil(t, filter.ServiceName)
					return 2400, nil
				},
			},
			checkResult: func(t *testing.T, got int) {
				require.Equal(t, 2400, got)
			},
		},
		{
			name: "invalid from format",
			filter: TotalCostFilter{
				From: "2025-07",
				To:   "12-2025",
			},
			repo:    &fakeSubscriptionRepository{},
			wantErr: ErrInvalidInput,
		},
		{
			name: "to before from",
			filter: TotalCostFilter{
				From: "12-2025",
				To:   "07-2025",
			},
			repo:    &fakeSubscriptionRepository{},
			wantErr: ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewSubscriptionService(tt.repo)
			got, err := svc.CalculateTotalCost(context.Background(), tt.filter)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}

			require.NoError(t, err)
			if tt.checkResult != nil {
				tt.checkResult(t, got)
			}
		})
	}
}

func TestSubscriptionService_Delete(t *testing.T) {
	expectedID := uuid.New()

	tests := []struct {
		name    string
		id      string
		repo    *fakeSubscriptionRepository
		wantErr error
	}{
		{
			name: "successful delete",
			id:   expectedID.String(),
			repo: &fakeSubscriptionRepository{
				deleteFn: func(_ context.Context, id uuid.UUID) error {
					require.Equal(t, expectedID, id)
					return nil
				},
			},
		},
		{
			name:    "invalid uuid",
			id:      "bad-id",
			repo:    &fakeSubscriptionRepository{},
			wantErr: ErrInvalidInput,
		},
		{
			name: "not found",
			id:   uuid.New().String(),
			repo: &fakeSubscriptionRepository{
				deleteFn: func(_ context.Context, _ uuid.UUID) error {
					return repository.ErrSubscriptionNotFound
				},
			},
			wantErr: ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewSubscriptionService(tt.repo)
			err := svc.Delete(context.Background(), tt.id)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}

			require.NoError(t, err)
		})
	}
}

var _ SubscriptionRepository = (*fakeSubscriptionRepository)(nil)
