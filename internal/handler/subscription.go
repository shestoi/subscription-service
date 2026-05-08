package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"subscription-service/internal/dto"
	"subscription-service/internal/service"
)

type SubscriptionHandler struct {
	service SubscriptionService
	log     *slog.Logger
}

// NewSubscriptionHandler создает HTTP-обработчик подписок.
func NewSubscriptionHandler(service SubscriptionService, log *slog.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{
		service: service,
		log:     log,
	}
}

// RegisterRoutes регистрирует маршруты для обработчика подписок.
func (h *SubscriptionHandler) RegisterRoutes(r chi.Router) {
	r.Post("/subscriptions", h.Create)
	r.Get("/subscriptions", h.List)
	r.Get("/subscriptions/total", h.CalculateTotalCost)
	r.Get("/subscriptions/{id}", h.GetByID)
	r.Put("/subscriptions/{id}", h.Update)
	r.Delete("/subscriptions/{id}", h.Delete)
}

// Create godoc
// @Summary Create subscription
// @Description Creates a new subscription.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param request body dto.CreateSubscriptionRequest true "Subscription payload"
// @Success 201 {object} dto.SubscriptionResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /subscriptions [post]
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	created, err := h.service.Create(r.Context(), req)
	if err != nil {
		h.handleServiceError(w, err, "create subscription failed")
		return
	}

	writeJSON(w, http.StatusCreated, dto.NewSubscriptionResponse(created))
}

// List godoc
// @Summary List subscriptions
// @Description Returns subscriptions list with optional filters.
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "User ID"
// @Param service_name query string false "Service name"
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Success 200 {array} dto.SubscriptionResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /subscriptions [get]
func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter := service.ListSubscriptionsFilter{
		ServiceName: optionalQuery(query.Get("service_name")),
		UserID:      optionalQuery(query.Get("user_id")),
	}

	if rawLimit := query.Get("limit"); rawLimit != "" {
		limit, err := strconv.Atoi(rawLimit)
		if err != nil {
			writeError(w, http.StatusBadRequest, "limit must be a valid integer")
			return
		}
		filter.Limit = limit
	}

	if rawOffset := query.Get("offset"); rawOffset != "" {
		offset, err := strconv.Atoi(rawOffset)
		if err != nil {
			writeError(w, http.StatusBadRequest, "offset must be a valid integer")
			return
		}
		filter.Offset = offset
	}

	items, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleServiceError(w, err, "list subscriptions failed")
		return
	}

	response := make([]dto.SubscriptionResponse, 0, len(items))
	for _, sub := range items {
		response = append(response, dto.NewSubscriptionResponse(sub))
	}

	writeJSON(w, http.StatusOK, response)
}

// CalculateTotalCost godoc
// @Summary Calculate total subscription cost
// @Description Calculates total subscriptions cost for selected period.
// @Tags subscriptions
// @Produce json
// @Param from query string true "Start period in MM-YYYY format"
// @Param to query string true "End period in MM-YYYY format"
// @Param user_id query string false "User ID"
// @Param service_name query string false "Service name"
// @Success 200 {object} dto.TotalCostResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /subscriptions/total [get]
func (h *SubscriptionHandler) CalculateTotalCost(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter := service.TotalCostFilter{
		From:        query.Get("from"),
		To:          query.Get("to"),
		UserID:      optionalQuery(query.Get("user_id")),
		ServiceName: optionalQuery(query.Get("service_name")),
	}

	total, err := h.service.CalculateTotalCost(r.Context(), filter)
	if err != nil {
		h.handleServiceError(w, err, "calculate total cost failed")
		return
	}

	writeJSON(w, http.StatusOK, dto.TotalCostResponse{Total: total})
}

// GetByID godoc
// @Summary Get subscription by ID
// @Description Returns one subscription by ID.
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} dto.SubscriptionResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /subscriptions/{id} [get]
func (h *SubscriptionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	sub, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		h.handleServiceError(w, err, "get subscription by id failed")
		return
	}

	writeJSON(w, http.StatusOK, dto.NewSubscriptionResponse(sub))
}

// Update godoc
// @Summary Update subscription
// @Description Updates subscription fields by ID.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Param request body dto.UpdateSubscriptionRequest true "Update payload"
// @Success 200 {object} dto.SubscriptionResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req dto.UpdateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	updated, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		h.handleServiceError(w, err, "update subscription failed")
		return
	}

	writeJSON(w, http.StatusOK, dto.NewSubscriptionResponse(updated))
}

// Delete godoc
// @Summary Delete subscription
// @Description Deletes subscription by ID.
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 204
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.handleServiceError(w, err, "delete subscription failed")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *SubscriptionHandler) handleServiceError(w http.ResponseWriter, err error, logMessage string) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		h.log.Error(logMessage, "error", err.Error())
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, dto.ErrorResponse{Error: message})
}

func optionalQuery(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
