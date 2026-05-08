package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"

	"subscription-service/internal/middleware"
)

// NewRouter настраивает HTTP-маршруты и middleware приложения.
func NewRouter(log *slog.Logger, readiness func(context.Context) bool, subscriptionService SubscriptionService) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer(log))
	r.Use(middleware.RequestLogger(log))

	r.Get("/health", Health(readiness))
	r.Get("/swagger/*", httpSwagger.Handler())
	if subscriptionService != nil {
		subscriptionHandler := NewSubscriptionHandler(subscriptionService, log)
		subscriptionHandler.RegisterRoutes(r)
	}

	return r
}
