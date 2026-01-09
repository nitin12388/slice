package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gorilla/mux"

	"slice/internal/models"
	"slice/internal/service"
)

// OrderHandler handles HTTP requests for order operations.
type OrderHandler struct {
	svc service.OrderServicer
}

// NewOrderHandler creates a new OrderHandler.
func NewOrderHandler(svc service.OrderServicer) *OrderHandler {
	return &OrderHandler{svc: svc}
}

// CreateDraftOrderRequest is the expected JSON body for creating a draft order.
type CreateDraftOrderRequest struct {
	UserID       string               `json:"user_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Products     []ProductItemRequest `json:"products"`
	Address      AddressRequest       `json:"address"`
	Instructions string               `json:"instructions" example:"Please leave at the door"`
}

// ProductItemRequest represents a product in the order request.
type ProductItemRequest struct {
	ProductID string  `json:"product_id" example:"550e8400-e29b-41d4-a716-446655440001"`
	Price     float64 `json:"price" example:"29.99"`
	Quantity  int     `json:"quantity" example:"2"`
}

// AddressRequest represents address data in the request.
type AddressRequest struct {
	Lat         float64 `json:"lat" example:"37.7749"`
	Lng         float64 `json:"lng" example:"-122.4194"`
	City        string  `json:"city" example:"San Francisco"`
	AddressText string  `json:"address_text" example:"123 Main St, Apt 4B"`
}

// OrderResponse is the JSON response for order data.
type OrderResponse struct {
	ID            string  `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	UserID        string  `json:"user_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	PaymentID     string  `json:"payment_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Amount        float64 `json:"amount" example:"59.98"`
	AddressID     string  `json:"address_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	State         string  `json:"state" example:"DRAFT"`
	Type          string  `json:"type" example:"DELIVERY"`
	ParentOrderID string  `json:"parent_order_id,omitempty" example:""`
	CreatedAt     string  `json:"created_at" example:"2024-01-09T10:30:00Z"`
	UpdatedAt     string  `json:"updated_at" example:"2024-01-09T10:30:00Z"`
}

// OrderDetailResponse includes order with products and instructions.
type OrderDetailResponse struct {
	Order        OrderResponse          `json:"order"`
	Products     []OrderProductResponse `json:"products"`
	Instructions string                 `json:"instructions,omitempty"`
}

// OrderProductResponse is the JSON response for order product data.
type OrderProductResponse struct {
	ID        string  `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	ProductID string  `json:"product_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Price     float64 `json:"price" example:"29.99"`
	Quantity  int     `json:"quantity" example:"2"`
}

// UpdatePaymentStatusRequest is the expected JSON body for updating payment status.
type UpdatePaymentStatusRequest struct {
	PaymentID string `json:"payment_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Status    string `json:"status" example:"SUCCESS" enums:"SUCCESS,FAILED,PENDING"`
}

// CreateDraftOrder handles POST /orders/draft
// @Summary Create a draft order
// @Description Create a new order in DRAFT state with products, address, and optional instructions. Soft-allocates inventory.
// @Tags orders
// @Accept json
// @Produce json
// @Param order body CreateDraftOrderRequest true "Draft order to create"
// @Success 201 {object} OrderResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/orders/draft [post]
func (h *OrderHandler) CreateDraftOrder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req CreateDraftOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if req.UserID == "" {
		h.respondError(w, "user_id is required", http.StatusBadRequest)
		return
	}
	if len(req.Products) == 0 {
		h.respondError(w, "at least one product is required", http.StatusBadRequest)
		return
	}

	// Convert to service request
	products := make([]service.ProductItem, len(req.Products))
	for i, p := range req.Products {
		products[i] = service.ProductItem{
			ProductID: p.ProductID,
			Price:     p.Price,
			Quantity:  p.Quantity,
		}
	}

	svcReq := service.CreateDraftOrderRequest{
		UserID:   req.UserID,
		Products: products,
		Address: &service.AddressInput{
			Lat:         req.Address.Lat,
			Lng:         req.Address.Lng,
			City:        req.Address.City,
			AddressText: req.Address.AddressText,
		},
		Instructions: req.Instructions,
	}

	order, err := h.svc.CreateDraftOrder(ctx, svcReq)
	if err != nil {
		if errors.Is(err, service.ErrInventoryAllocation) {
			h.respondError(w, "inventory allocation failed: "+err.Error(), http.StatusConflict)
			return
		}
		h.respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := OrderResponse{
		ID:            order.ID,
		UserID:        order.UserID,
		PaymentID:     order.PaymentID,
		Amount:        order.Amount,
		AddressID:     order.AddressID,
		State:         string(order.State),
		Type:          string(order.Type),
		ParentOrderID: order.ParentOrderID,
		CreatedAt:     order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:     order.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", "/api/v1/orders/"+order.ID)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

// GetOrderByID handles GET /orders/{id}
// @Summary Get order by ID
// @Description Get an order with its products and instructions
// @Tags orders
// @Accept json
// @Produce json
// @Param id path string true "Order UUID"
// @Success 200 {object} OrderDetailResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/orders/{id} [get]
func (h *OrderHandler) GetOrderByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		h.respondError(w, "order id is required", http.StatusBadRequest)
		return
	}

	order, err := h.svc.GetOrderByID(ctx, id)
	if err != nil {
		if errors.Is(err, service.ErrOrderNotFound) {
			h.respondError(w, "order not found", http.StatusNotFound)
			return
		}
		h.respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get order products
	products, err := h.svc.GetOrderProducts(ctx, id)
	if err != nil {
		h.respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get order instruction
	instruction, err := h.svc.GetOrderInstruction(ctx, id)
	if err != nil {
		h.respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Build response
	productResponses := make([]OrderProductResponse, len(products))
	for i, p := range products {
		productResponses[i] = OrderProductResponse{
			ID:        p.ID,
			ProductID: p.ProductID,
			Price:     p.Price,
			Quantity:  p.Quantity,
		}
	}

	resp := OrderDetailResponse{
		Order: OrderResponse{
			ID:        order.ID,
			UserID:    order.UserID,
			PaymentID: order.PaymentID,
			Amount:    order.Amount,
			AddressID: order.AddressID,
			State:     string(order.State),
			CreatedAt: order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt: order.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		},
		Products: productResponses,
	}

	if instruction != nil {
		resp.Instructions = instruction.Instructions
	}

	h.respondJSON(w, resp, http.StatusOK)
}

// UpdatePaymentStatus handles POST /orders/payment-status
// @Summary Update payment status
// @Description Update payment status and transition order state. If payment is SUCCESS, order moves from DRAFT to PLACED.
// @Tags orders
// @Accept json
// @Produce json
// @Param request body UpdatePaymentStatusRequest true "Payment status update"
// @Success 200 {object} OrderResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse "Invalid state transition"
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/orders/payment-status [post]
func (h *OrderHandler) UpdatePaymentStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req UpdatePaymentStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if req.PaymentID == "" {
		h.respondError(w, "payment_id is required", http.StatusBadRequest)
		return
	}
	if req.Status == "" {
		h.respondError(w, "status is required", http.StatusBadRequest)
		return
	}

	// Convert string to PaymentStatus
	var status models.PaymentStatus
	switch req.Status {
	case "SUCCESS":
		status = models.PaymentStatusSuccess
	case "FAILED":
		status = models.PaymentStatusFailed
	case "PENDING":
		status = models.PaymentStatusPending
	default:
		h.respondError(w, "invalid status, must be SUCCESS, FAILED, or PENDING", http.StatusBadRequest)
		return
	}

	order, err := h.svc.UpdatePaymentStatus(ctx, req.PaymentID, status)
	if err != nil {
		if errors.Is(err, service.ErrOrderNotFound) {
			h.respondError(w, "order not found for payment_id", http.StatusNotFound)
			return
		}
		if errors.Is(err, service.ErrInvalidStateTransition) {
			h.respondError(w, err.Error(), http.StatusConflict)
			return
		}
		if errors.Is(err, service.ErrPaymentFailed) {
			h.respondError(w, "payment failed", http.StatusPaymentRequired)
			return
		}
		h.respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := OrderResponse{
		ID:            order.ID,
		UserID:        order.UserID,
		PaymentID:     order.PaymentID,
		Amount:        order.Amount,
		AddressID:     order.AddressID,
		State:         string(order.State),
		Type:          string(order.Type),
		ParentOrderID: order.ParentOrderID,
		CreatedAt:     order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:     order.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	h.respondJSON(w, resp, http.StatusOK)
}

// GetOrdersByUserID handles GET /orders?user_id={user_id}
// @Summary Get orders by user ID
// @Description Get all orders for a user
// @Tags orders
// @Accept json
// @Produce json
// @Param user_id query string true "User UUID"
// @Success 200 {array} OrderResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/orders [get]
func (h *OrderHandler) GetOrdersByUserID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		h.respondError(w, "user_id query parameter is required", http.StatusBadRequest)
		return
	}

	orders, err := h.svc.GetOrdersByUserID(ctx, userID)
	if err != nil {
		h.respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	responses := make([]OrderResponse, len(orders))
	for i, order := range orders {
		responses[i] = OrderResponse{
			ID:            order.ID,
			UserID:        order.UserID,
			PaymentID:     order.PaymentID,
			Amount:        order.Amount,
			AddressID:     order.AddressID,
			State:         string(order.State),
			Type:          string(order.Type),
			ParentOrderID: order.ParentOrderID,
			CreatedAt:     order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt:     order.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	h.respondJSON(w, responses, http.StatusOK)
}

// CreateChildOrderRequest is the expected JSON body for creating a child (return) order.
type CreateChildOrderRequest struct {
	OrderID  string               `json:"order_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Products []ProductItemRequest `json:"products"`
}

// CreateChildOrder handles POST /orders/{id}/child
// @Summary Create a child (return) order
// @Description Create a return order with products and automatically initiate a refund for the total amount of products
// @Tags orders
// @Accept json
// @Produce json
// @Param order body CreateChildOrderRequest true "Child order to create"
// @Success 201 {object} OrderResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/orders/child [post]
func (h *OrderHandler) CreateChildOrder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req CreateChildOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if req.OrderID == "" {
		h.respondError(w, "order_id is required", http.StatusBadRequest)
		return
	}
	if len(req.Products) == 0 {
		h.respondError(w, "at least one product is required", http.StatusBadRequest)
		return
	}

	// Convert to service request
	products := make([]service.ProductItem, len(req.Products))
	for i, p := range req.Products {
		products[i] = service.ProductItem{
			ProductID: p.ProductID,
			Price:     p.Price,
			Quantity:  p.Quantity,
		}
	}

	svcReq := service.CreateChildOrderRequest{
		OrderID:  req.OrderID,
		Products: products,
	}

	order, err := h.svc.CreateChildOrder(ctx, svcReq)
	if err != nil {
		if errors.Is(err, service.ErrOrderNotFound) {
			h.respondError(w, "order not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, service.ErrRefundExceedsOrder) {
			h.respondError(w, err.Error(), http.StatusBadRequest)
			return
		}
		h.respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := OrderResponse{
		ID:           order.ID,
		UserID:       order.UserID,
		PaymentID:    order.PaymentID,
		Amount:       order.Amount,
		AddressID:    order.AddressID,
		State:        string(order.State),
		Type:         string(order.Type),
		ParentOrderID: order.ParentOrderID,
		CreatedAt:    order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:    order.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", "/api/v1/orders/"+order.ID)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

// respondJSON writes a JSON response with the given status code.
func (h *OrderHandler) respondJSON(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// respondError writes an error JSON response with the given status code.
func (h *OrderHandler) respondError(w http.ResponseWriter, message string, status int) {
	h.respondJSON(w, ErrorResponse{Error: message}, status)
}
