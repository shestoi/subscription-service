package model

// Пакет model предназначен для доменных сущностей.

import (
	"time"

	"github.com/google/uuid"
)

// Subscription — доменная модель подписки в сервисе.
type Subscription struct {
	ID          uuid.UUID
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartDate   time.Time
	EndDate     *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
