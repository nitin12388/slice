package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gorilla/mux"

	"slice/internal/service"
)

// RefundHandler handles HTTP requests for refund operations.
type RefundHandler struct {
	svc service.RefundServicer
}

// NewRefundHandler creates a new RefundHandler.
func NewRefundHandler(svc service.RefundServicer) *RefundHandler {
	return &RefundHandler{svc: svc}
}

// InitiateRefundRequest is the expected JSON body for initiating a refund.
type InitiateRefundRequest struct {
	OrderID string  `json:"order_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Amount  float64 `json:"amount" example:"29.99"`
}

// RefundResponse is the JSON response for refund data.
type RefundResponse struct {
	ID        string  `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Amount    float64 `json:"amount" example:"29.99"`
	OrderID   string  `json:"order_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Status    string  `json:"status" example:"PENDING"`
	CreatedAt string  `json:"created_at" example:"2024-01-09T10:30:00Z"`
	UpdatedAt string  `json:"updated_at" example:"2024-01-09T10:30:00Z"`
}

// InitiateRefund handles POST /refunds/initiate
// @Summary Initiate a refund
// @Description Validates the refund amount and creates a refund entry with PENDING status
// @Tags refunds
// @Accept json
// @Produce json
// @Param refund body InitiateRefundRequest true "Refund to initiate"
// @Success 201 {object} RefundResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/refunds/initiate [post]
func (h *RefundHandler) InitiateRefund(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req InitiateRefundRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if req.OrderID == "" {
		h.respondError(w, "order_id is required", http.StatusBadRequest)
		return
	}
	if req.Amount <= 0 {
		h.respondError(w, "amount must be greater than 0", http.StatusBadRequest)
		return
	}

	svcReq := service.InitiateRefundRequest{
		OrderID: req.OrderID,
		Amount:  req.Amount,
	}

	refund, err := h.svc.InitiateRefund(ctx, svcReq)
	if err != nil {
		if errors.Is(err, service.ErrOrderNotFound) {
			h.respondError(w, "order not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, service.ErrInvalidRefundAmount) {
			h.respondError(w, err.Error(), http.StatusBadRequest)
			return
		}
		if errors.Is(err, service.ErrRefundExceedsOrder) {
			h.respondError(w, err.Error(), http.StatusBadRequest)
			return
		}
		h.respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := RefundResponse{
		ID:        refund.ID,
		Amount:    refund.Amount,
		OrderID:   refund.OrderID,
		Status:    string(refund.Status),
		CreatedAt: refund.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: refund.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", "/api/v1/refunds/"+refund.ID)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

// GetRefundByID handles GET /refunds/{id}
// @Summary Get refund by ID
// @Description Get a refund by its ID
// @Tags refunds
// @Accept json
// @Produce json
// @Param id path string true "Refund UUID"
// @Success 200 {object} RefundResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/refunds/{id} [get]
func (h *RefundHandler) GetRefundByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		h.respondError(w, "refund id is required", http.StatusBadRequest)
		return
	}

	refund, err := h.svc.GetRefundByID(ctx, id)
	if err != nil {
		if errors.Is(err, service.ErrRefundNotFound) {
			h.respondError(w, "refund not found", http.StatusNotFound)
			return
		}
		h.respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := RefundResponse{
		ID:        refund.ID,
		Amount:    refund.Amount,
		OrderID:   refund.OrderID,
		Status:    string(refund.Status),
		CreatedAt: refund.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: refund.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	h.respondJSON(w, resp, http.StatusOK)
}

// respondJSON writes a JSON response with the given status code.
func (h *RefundHandler) respondJSON(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// respondError writes an error JSON response with the given status code.
func (h *RefundHandler) respondError(w http.ResponseWriter, message string, status int) {
	h.respondJSON(w, ErrorResponse{Error: message}, status)
}

