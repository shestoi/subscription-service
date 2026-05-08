package main

import (
	"log"

	_ "subscription-service/docs"
	"subscription-service/internal/app"
)

// @title Subscription Aggregation Service API
// @version 1.0
// @description REST API service for aggregating users online subscriptions.
// @host localhost:8080
// @BasePath /
// @schemes http
func main() {
	if err := app.Run(); err != nil {
		log.Fatalf("application failed: %v", err)
	}
}
