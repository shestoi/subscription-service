package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"subscription-service/internal/dto"
)

// Health godoc
// @Summary Health check
// @Description Checks that service is running and DB is reachable.
// @Tags health
// @Produce json
// @Success 200 {object} dto.HealthResponse
// @Success 503 {object} dto.HealthResponse
// @Router /health [get]
func Health(readiness func(context.Context) bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		statusCode := http.StatusOK
		status := "ok"

		if readiness != nil && !readiness(r.Context()) {
			statusCode = http.StatusServiceUnavailable
			status = "not ready"
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		_ = json.NewEncoder(w).Encode(dto.HealthResponse{Status: status})
	}
}
