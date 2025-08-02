package handler

import (
	"EffectiveMobileSubscriptionTest/internal/domain"
	"EffectiveMobileSubscriptionTest/internal/subRepository"
	"encoding/json"
	"fmt"
	"go.uber.org/zap"
	"net/http"
	"time"
)

type SubHandler struct {
	subRepo   *subRepository.SubRepository
	zapLogger *zap.Logger
}

func NewSubHandler(subRepo *subRepository.SubRepository, zapLogger *zap.Logger) *SubHandler {
	return &SubHandler{subRepo: subRepo, zapLogger: zapLogger}
}

// CreateSubscriptionPOST creates a new subscription
// @Summary Create a new subscription
// @Description Add a new service subscription for a user
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body domain.SubscriptionInput true "Subscription data"
// @Success 200 {object} domain.Subscription
// @Failure 400 {object} domain.ErrorResponse "Invalid input"
// @Failure 500 {object} domain.ErrorResponse "Internal server error"
// @Router /subscription/create [post]
// @Example {json} Request-Example:
//
//	{
//	  "service_name": "Netflix",
//	  "price": 1000,
//	  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
//	  "start_date": "2023-01-01",
//	  "end_date": "2023-12-31"
//	}
func (h *SubHandler) CreateSubscriptionPOST(w http.ResponseWriter, r *http.Request) {
	const op = "internal.handler.SubHandler.CreateSubscriptionPOST"

	if !h.validateMethod(w, r, op, "POST") {
		return
	}

	if !h.validateHeader(w, r, op, "application/json") {
		return
	}

	var subRequest domain.SubscriptionInput

	if err := json.NewDecoder(r.Body).Decode(&subRequest); err != nil {
		h.zapLogger.Error("Error decoding body",
			zap.String("location", op),
			zap.Error(err))
		http.Error(w, "Error decoding body", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	subResponse, err := h.subRepo.CreateSubscription(r.Context(), subRequest)
	if err != nil {
		h.zapLogger.Error("Error creating sub",
			zap.String("location", op),
			zap.Error(err))
		http.Error(w, fmt.Sprintf("Error creating sub: %s", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(subResponse); err != nil {
		h.zapLogger.Error("Error encoding response",
			zap.String("location", op),
			zap.Error(err))
		http.Error(w, fmt.Sprintf("Error encoding response: %s", err), http.StatusInternalServerError)
		return
	}

	h.zapLogger.Info("Successfully created sub",
		zap.String("location", op),
		zap.String("id", subResponse.ID),
		zap.Time("created at:", time.Now()))

}

// SubscriptionGET gets subscription details
// @Summary Get subscription details
// @Description Get details of a specific subscription
// @Tags subscriptions
// @Produce json
// @Param sub_id query string true "Subscription ID" Example(7d4e3f2a-1b0c-4d5e-8f9a-7b6c5d4e3f2a)
// @Success 200 {object} domain.Subscription
// @Failure 404 {object} domain.ErrorResponse "Not found"
// @Failure 500 {object} domain.ErrorResponse "Internal server error"
// @Router /subscription/get [get]
func (h *SubHandler) SubscriptionGET(w http.ResponseWriter, r *http.Request) {
	const op = "internal.handler.subHandler.SubscriptionGET"

	if !h.validateMethod(w, r, op, "GET") {
		return
	}

	uuidID := r.URL.Query().Get("sub_id")

	subResponse, err := h.subRepo.GetSubscription(uuidID)
	if err != nil {
		h.zapLogger.Error("Error getting sub",
			zap.String("location", op),
			zap.Error(err))
		http.Error(w, fmt.Sprintf("Error getting sub: %s", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(subResponse); err != nil {
		h.zapLogger.Error("Error encoding response",
			zap.String("location", op),
			zap.Error(err))
		http.Error(w, fmt.Sprintf("Error encoding response: %s", err), http.StatusInternalServerError)
		return
	}

	h.zapLogger.Info("Successfully got sub",
		zap.String("location", op),
		zap.String("id", subResponse.ID),
		zap.Time("logged at:", time.Now()))

}

// SubscriptionUPDATE updates a subscription
// @Summary Update subscription
// @Description Update existing subscription details
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param sub_id query string true "Subscription ID" Example(7d4e3f2a-1b0c-4d5e-8f9a-7b6c5d4e3f2a)
// @Param subscription body domain.SubscriptionUpdate true "Subscription update data"
// @Success 200 {object} domain.Subscription
// @Failure 400 {object} domain.ErrorResponse "Invalid input"
// @Failure 404 {object} domain.ErrorResponse "Not found"
// @Failure 500 {object} domain.ErrorResponse "Internal server error"
// @Router /subscription/update [patch]
// @Example {json} Request-Example:
//
//	{
//	  "service_name": "Spotify Premium",
//	  "price": 500
//	}
func (h *SubHandler) SubscriptionUPDATE(w http.ResponseWriter, r *http.Request) {
	const op = "internal.handler.subHandler.SubscriptionUPDATE"

	if !h.validateMethod(w, r, op, "PATCH") {
		return
	}

	if !h.validateHeader(w, r, op, "application/json") {
		return
	}

	uuidID := r.URL.Query().Get("sub_id")

	var subUpdateRequest domain.SubscriptionUpdate

	if err := json.NewDecoder(r.Body).Decode(&subUpdateRequest); err != nil {
		h.zapLogger.Error("Error decoding body",
			zap.String("location", op),
			zap.Error(err))
		http.Error(w, fmt.Sprintf("Error decoding request body: %v", err), http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	subResponse, err := h.subRepo.UpdateSubscription(r.Context(), uuidID, &subUpdateRequest)
	if err != nil {
		h.zapLogger.Error("Error updating sub",
			zap.String("location", op),
			zap.Error(err))
		http.Error(w, fmt.Sprintf("Error updating subscription: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(subResponse); err != nil {
		h.zapLogger.Error("Error encoding response",
			zap.String("location", op),
			zap.Error(err))
		http.Error(w, fmt.Sprintf("Error encoding response: %s", err), http.StatusInternalServerError)
		return
	}

	h.zapLogger.Info("Successfully updated sub",
		zap.String("location", op),
		zap.String("id", subResponse.ID),
		zap.Time("updated at:", time.Now()))

}

// SubscriptionDELETE deletes a subscription
// @Summary Delete subscription
// @Description Delete an existing subscription
// @Tags subscriptions
// @Param sub_id query string true "Subscription ID"
// @Success 204 "No content"
// @Failure 404 {string} string "Not found"
// @Failure 500 {string} string "Internal server error"
// @Router /subscription/delete [delete]
func (h *SubHandler) SubscriptionDELETE(w http.ResponseWriter, r *http.Request) {
	const op = "internal.handler.subHandler.SubscriptionDELETE"

	if !h.validateMethod(w, r, op, "DELETE") {
		return
	}

	uuidID := r.URL.Query().Get("sub_id")

	if err := h.subRepo.DeleteSubscription(r.Context(), uuidID); err != nil {
		h.zapLogger.Error("Error deleting sub",
			zap.String("location", op),
			zap.Error(err))
		http.Error(w, fmt.Sprintf("Error deleting sub: %s", err), http.StatusInternalServerError)
		return
	}

	w.Write([]byte(fmt.Sprintf("Subscription record with ID: %s deleted", uuidID)))
	w.WriteHeader(http.StatusNoContent)

	h.zapLogger.Info("Successfully deleted sub",
		zap.String("location", op),
		zap.String("id", uuidID),
		zap.Time("deleted at:", time.Now()))

}

// SubscriptionListGET lists subscriptions with pagination
// @Summary List subscriptions
// @Description Get list of subscriptions with pagination
// @Tags subscriptions
// @Produce json
// @Param limit query string true "Limit"
// @Param offset query string true "Offset"
// @Success 200 {array} domain.Subscription
// @Failure 400 {string} string "Invalid parameters"
// @Failure 500 {string} string "Internal server error"
// @Router /subscription/list [get]
func (h *SubHandler) SubscriptionListGET(w http.ResponseWriter, r *http.Request) {
	const op = "internal.handler.subHandler.SubscriptionListGET"

	if !h.validateMethod(w, r, op, "GET") {
		return
	}

	limit := r.URL.Query().Get("limit")
	offset := r.URL.Query().Get("offset")

	subscriptionResponse, err := h.subRepo.ListSubscriptions(r.Context(), &domain.SubscriptionPaginationList{Limit: limit, Offset: offset})
	if err != nil {
		h.zapLogger.Error("Error listing sub",
			zap.String("location", op),
			zap.Error(err))
		http.Error(w, fmt.Sprintf("Error listing sub: %s", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(subscriptionResponse); err != nil {
		h.zapLogger.Error("Error encoding response",
			zap.String("location", op),
			zap.Error(err))
		http.Error(w, fmt.Sprintf("Error encoding response: %s", err), http.StatusInternalServerError)
		return
	}

	h.zapLogger.Info("Successfully listed sub",
		zap.String("location", op),
		zap.String("limit", limit),
		zap.String("offset", offset),
		zap.Time("listed at:", time.Now()))

}

// SubscriptionCostPOST calculates total cost
// @Summary Calculate subscription cost
// @Description Calculate total cost of subscriptions for a period
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param costData body domain.SubscriptionCost true "Cost calculation parameters"
// @Success 200 {object} domain.CostResponse
// @Failure 400 {object} domain.ErrorResponse "Invalid input"
// @Failure 500 {object} domain.ErrorResponse "Internal server error"
// @Router /subscription/cost [post]
// @Example {json} Request-Example:
//
//	{
//	  "start_date": "2023-01-01",
//	  "end_date": "2023-12-31",
//	  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
//	  "service_name": "Netflix"
//	}
func (h *SubHandler) SubscriptionCostPOST(w http.ResponseWriter, r *http.Request) {
	const op = "internal.handler.subHandler.SubscriptionCostGET"

	if !h.validateMethod(w, r, op, "POST") {
		return
	}

	if !h.validateHeader(w, r, op, "application/json") {
		return
	}

	var subCostRequest domain.SubscriptionCost

	if err := json.NewDecoder(r.Body).Decode(&subCostRequest); err != nil {
		h.zapLogger.Error("Error decoding body",
			zap.String("location", op),
			zap.Error(err))
		http.Error(w, fmt.Sprintf("Error decoding body: %s", err), http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	totalCost, err := h.subRepo.GetSubscriptionsTotalCost(r.Context(), &subCostRequest)
	if err != nil {
		h.zapLogger.Error("Error getting total cost",
			zap.String("location", op),
			zap.Error(err))
		http.Error(w, fmt.Sprintf("Error getting total cost: %s", err), http.StatusInternalServerError)
		return
	}

	w.Write([]byte(fmt.Sprintf("Total cost for the period from %s to %s = %d", subCostRequest.StartDate, subCostRequest.EndDate, totalCost)))
	w.WriteHeader(http.StatusOK)

	h.zapLogger.Info("Successfully got sub cost",
		zap.String("location", op),
		zap.Time("handled at:", time.Now()))

}
