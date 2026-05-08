package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"subscription-service/internal/model"
)

var (
	ErrSubscriptionNotFound = errors.New("subscription not found")
)

// SubscriptionRepository отвечает только за SQL-операции с таблицей subscriptions.
type SubscriptionRepository struct {
	pool *pgxpool.Pool
}

// NewSubscriptionRepository создает репозиторий подписок.
func NewSubscriptionRepository(pool *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{pool: pool}
}

// SubscriptionFilter - фильтр для списка подписок.
type SubscriptionFilter struct {
	UserID      *uuid.UUID
	ServiceName *string
	Limit       int
	Offset      int
}

type TotalCostFilter struct {
	From        time.Time
	To          time.Time
	UserID      *uuid.UUID
	ServiceName *string
}

// Create создает запись подписки и возвращает сохраненную модель.
func (r *SubscriptionRepository) Create(ctx context.Context, sub model.Subscription) (model.Subscription, error) {
	if sub.ID == uuid.Nil {
		sub.ID = uuid.New()
	}

	now := time.Now().UTC()
	if sub.CreatedAt.IsZero() {
		sub.CreatedAt = now
	}
	if sub.UpdatedAt.IsZero() {
		sub.UpdatedAt = now
	}

	query := `
		INSERT INTO subscriptions (
			id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at 
	`
	// RETURNING - возвращает сгенерированные значения из INSERT, UPDATE или DELETE.
	row := r.pool.QueryRow( // QueryRow - выполняет запрос к базе данных и возвращает строку.
		ctx,
		query,
		sub.ID,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
		sub.CreatedAt,
		sub.UpdatedAt,
	)

	created, err := scanSubscription(row) // scanSubscription(row) - сканирует строку из базы данных в модель подписки.
	if err != nil {
		return model.Subscription{}, fmt.Errorf("create subscription: %w", err)
	}

	return created, nil
}

// GetByID возвращает подписку по идентификатору.
func (r *SubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	sub, err := scanSubscription(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Subscription{}, ErrSubscriptionNotFound
		}
		return model.Subscription{}, fmt.Errorf("get subscription by id: %w", err)
	}

	return sub, nil
}

// List возвращает список подписок с учетом фильтра и пагинации.
func (r *SubscriptionRepository) List(ctx context.Context, filter SubscriptionFilter) ([]model.Subscription, error) {
	filter = normalizeFilter(filter)
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
	`

	var (
		conditions []string
		args       []any
	)

	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", len(args)))
	}

	if filter.ServiceName != nil {
		args = append(args, *filter.ServiceName)
		conditions = append(conditions, fmt.Sprintf("service_name = $%d", len(args)))
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	args = append(args, filter.Limit)
	limitPlaceholder := len(args)

	args = append(args, filter.Offset)
	offsetPlaceholder := len(args)

	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", limitPlaceholder, offsetPlaceholder)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	defer rows.Close()

	result := make([]model.Subscription, 0)
	for rows.Next() {
		sub, scanErr := scanSubscription(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan subscription row: %w", scanErr)
		}
		result = append(result, sub)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate subscription rows: %w", err)
	}

	return result, nil
}

// Update обновляет подписку и возвращает актуальную запись.
func (r *SubscriptionRepository) Update(ctx context.Context, sub model.Subscription) (model.Subscription, error) {
	sub.UpdatedAt = time.Now().UTC()

	query := `
		UPDATE subscriptions
		SET service_name = $2,
		    price = $3,
		    user_id = $4,
		    start_date = $5,
		    end_date = $6,
		    updated_at = $7
		WHERE id = $1
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		sub.ID,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
		sub.UpdatedAt,
	)

	updated, err := scanSubscription(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Subscription{}, ErrSubscriptionNotFound
		}
		return model.Subscription{}, fmt.Errorf("update subscription: %w", err)
	}

	return updated, nil
}

// Delete удаляет подписку по идентификатору.
func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, "DELETE FROM subscriptions WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete subscription: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrSubscriptionNotFound
	}

	return nil
}

// CalculateTotalCost считает суммарную стоимость подписок за период.
func (r *SubscriptionRepository) CalculateTotalCost(ctx context.Context, filter TotalCostFilter) (int, error) {
	query := `
		SELECT price, start_date, end_date
		FROM subscriptions
		WHERE start_date <= $1
		  AND (end_date IS NULL OR end_date >= $2)
	`

	args := []any{filter.To, filter.From}

	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		query += fmt.Sprintf(" AND user_id = $%d", len(args))
	}

	if filter.ServiceName != nil {
		args = append(args, *filter.ServiceName)
		query += fmt.Sprintf(" AND service_name = $%d", len(args))
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("calculate total cost query: %w", err)
	}
	defer rows.Close()

	total := 0
	for rows.Next() {
		var (
			price     int
			startDate time.Time
			endDate   pgtype.Date
		)

		if err = rows.Scan(&price, &startDate, &endDate); err != nil {
			return 0, fmt.Errorf("scan total cost row: %w", err)
		}
		intersectionStart := maxMonth(startDate, filter.From)
		intersectionEnd := filter.To

		if endDate.Valid {
			intersectionEnd = minMonth(endDate.Time, filter.To)
		}

		if intersectionEnd.Before(intersectionStart) {
			continue
		}

		months := monthsInclusive(intersectionStart, intersectionEnd)
		total += price * months
	}

	if err = rows.Err(); err != nil {
		return 0, fmt.Errorf("iterate total cost rows: %w", err)
	}

	return total, nil
}

type scanner interface {
	Scan(dest ...any) error
}

// scanSubscription сканирует строку из базы данных в модель подписки.
func scanSubscription(row scanner) (model.Subscription, error) {
	var (
		sub     model.Subscription
		endDate pgtype.Date
	)

	err := row.Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserID,
		&sub.StartDate,
		&endDate,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	)
	if err != nil {
		return model.Subscription{}, err
	}

	if endDate.Valid {
		value := endDate.Time
		sub.EndDate = &value
	}

	return sub, nil
}

func normalizeFilter(filter SubscriptionFilter) SubscriptionFilter {
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	return filter
}

// monthsInclusive считает количество месяцев между from и to включительно.
func monthsInclusive(from, to time.Time) int {
	return (to.Year()-from.Year())*12 + int(to.Month()-from.Month()) + 1
}

func maxMonth(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func minMonth(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
