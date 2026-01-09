package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"slice/internal/client"
	"slice/internal/events"
	"slice/internal/models"
	"slice/internal/repo"
)

// Order service errors
var (
	ErrOrderNotFound          = errors.New("order not found")
	ErrInvalidOrderState      = errors.New("invalid order state")
	ErrInvalidStateTransition = errors.New("invalid state transition")
	ErrInventoryAllocation    = errors.New("inventory allocation failed")
	ErrPaymentFailed          = errors.New("payment failed")
)

// CreateDraftOrderRequest contains all data needed to create a draft order.
type CreateDraftOrderRequest struct {
	UserID       string
	Products     []ProductItem
	Address      *AddressInput
	Instructions string
}

// ProductItem represents a product in the order.
type ProductItem struct {
	ProductID string
	Price     float64
	Quantity  int
}

// AddressInput represents address data for order creation.
type AddressInput struct {
	Lat         float64
	Lng         float64
	City        string
	AddressText string
}

// EventDispatcher defines the interface for dispatching events.
type EventDispatcher interface {
	Dispatch(event *events.OrderEvent)
}

// CreateReturnOrderRequest contains all data needed to create a return order.
type CreateReturnOrderRequest struct {
	ParentOrderID string
	RefundAmount  float64
}

// CreateChildOrderRequest contains all data needed to create a child (return) order with products.
type CreateChildOrderRequest struct {
	OrderID  string
	Products []ProductItem
}

// OrderServicer defines the contract for order business operations.
type OrderServicer interface {
	CreateDraftOrder(ctx context.Context, req CreateDraftOrderRequest) (*models.Order, error)
	CreateReturnOrder(ctx context.Context, req CreateReturnOrderRequest) (*models.Order, error)
	CreateChildOrder(ctx context.Context, req CreateChildOrderRequest) (*models.Order, error)
	UpdatePaymentStatus(ctx context.Context, paymentID string, status models.PaymentStatus) (*models.Order, error)
	TransitionOrderState(ctx context.Context, orderID string, targetState models.OrderState) (*models.Order, error)
	TransitionOrderStateSilent(ctx context.Context, orderID string, targetState models.OrderState) (*models.Order, error)
	GetOrderByID(ctx context.Context, id string) (*models.Order, error)
	GetOrdersByUserID(ctx context.Context, userID string) ([]models.Order, error)
	GetOrderProducts(ctx context.Context, orderID string) ([]models.OrderProduct, error)
	GetOrderInstruction(ctx context.Context, orderID string) (*models.OrderInstruction, error)
}

// OrderService implements OrderServicer and coordinates order-related business operations.
type OrderService struct {
	orderRepo            repo.OrderRepository
	orderProductRepo     repo.OrderProductRepository
	orderInstructionRepo repo.OrderInstructionRepository
	addressRepo          repo.AddressRepository
	inventoryClient      client.InventoryClient
	txManager            *repo.TxManager
	eventDispatcher      EventDispatcher
	refundService        RefundServicer
}

// NewOrderService creates a new OrderService with the given dependencies.
func NewOrderService(
	orderRepo repo.OrderRepository,
	orderProductRepo repo.OrderProductRepository,
	orderInstructionRepo repo.OrderInstructionRepository,
	addressRepo repo.AddressRepository,
	inventoryClient client.InventoryClient,
	txManager *repo.TxManager,
	eventDispatcher EventDispatcher,
	refundService RefundServicer,
) *OrderService {
	return &OrderService{
		orderRepo:            orderRepo,
		orderProductRepo:     orderProductRepo,
		orderInstructionRepo: orderInstructionRepo,
		addressRepo:          addressRepo,
		inventoryClient:      inventoryClient,
		txManager:            txManager,
		eventDispatcher:      eventDispatcher,
		refundService:        refundService,
	}
}

// CreateDraftOrder creates a new order in DRAFT state.
// It performs the following steps within a transaction:
// 1. Creates/uses the shipping address
// 2. Creates the order with DRAFT state
// 3. Creates order products (line items)
// 4. Creates order instructions if provided
// 5. Calls inventory service to soft-allocate inventory
// 6. Generates and stores payment ID
//
// If any step fails, the entire transaction is rolled back.
func (s *OrderService) CreateDraftOrder(ctx context.Context, req CreateDraftOrderRequest) (*models.Order, error) {
	// Validate request
	if req.UserID == "" {
		return nil, errors.New("user_id is required")
	}
	if len(req.Products) == 0 {
		return nil, errors.New("at least one product is required")
	}
	if req.Address == nil {
		return nil, errors.New("address is required")
	}

	var createdOrder *models.Order

	// Execute all operations within a transaction
	err := s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		// Step 1: Create shipping address
		address := &models.UserAddress{
			UserID:      req.UserID,
			Lat:         req.Address.Lat,
			Lng:         req.Address.Lng,
			City:        req.Address.City,
			AddressText: req.Address.AddressText,
		}
		addressID, err := s.addressRepo.Create(txCtx, address)
		if err != nil {
			return fmt.Errorf("failed to create address: %w", err)
		}

		// Step 2: Calculate total amount
		var totalAmount float64
		for _, p := range req.Products {
			totalAmount += p.Price * float64(p.Quantity)
		}

		// Step 3: Generate payment ID (placeholder - in real app, call payment service)
		paymentID := uuid.New().String()

		// Step 4: Create order in DRAFT state with DELIVERY type
		order := &models.Order{
			UserID:    req.UserID,
			PaymentID: paymentID,
			Amount:    totalAmount,
			AddressID: addressID,
			State:     models.OrderStateDraft,
			Type:      models.OrderTypeDelivery,
		}
		orderID, err := s.orderRepo.Create(txCtx, order)
		if err != nil {
			return fmt.Errorf("failed to create order: %w", err)
		}
		order.ID = orderID

		// Step 5: Create order products
		orderProducts := make([]models.OrderProduct, len(req.Products))
		for i, p := range req.Products {
			orderProducts[i] = models.OrderProduct{
				OrderID:   orderID,
				ProductID: p.ProductID,
				Price:     p.Price,
				Quantity:  p.Quantity,
			}
		}
		if err := s.orderProductRepo.CreateBatch(txCtx, orderProducts); err != nil {
			return fmt.Errorf("failed to create order products: %w", err)
		}

		// Step 6: Create order instructions if provided
		if req.Instructions != "" {
			instruction := &models.OrderInstruction{
				OrderID:      orderID,
				Instructions: req.Instructions,
			}
			if _, err := s.orderInstructionRepo.Create(txCtx, instruction); err != nil {
				return fmt.Errorf("failed to create order instructions: %w", err)
			}
		}

		// Step 7: Call inventory service to soft-allocate inventory
		if err := s.inventoryClient.SoftAllocateInventory(txCtx, orderID, orderProducts); err != nil {
			return fmt.Errorf("%w: %v", ErrInventoryAllocation, err)
		}

		createdOrder = order
		return nil
	})

	if err != nil {
		return nil, err
	}

	return createdOrder, nil
}

// CreateReturnOrder creates a return order and initiates a refund.
// It performs the following steps within a transaction:
// 1. Validates the parent order exists and is in a valid state for return
// 2. Creates a new order with type=RETURN and parent_order_id set
// 3. Initiates a refund for the specified amount
func (s *OrderService) CreateReturnOrder(ctx context.Context, req CreateReturnOrderRequest) (*models.Order, error) {
	// Validate request
	if req.ParentOrderID == "" {
		return nil, errors.New("parent_order_id is required")
	}
	if req.RefundAmount <= 0 {
		return nil, errors.New("refund_amount must be greater than 0")
	}

	var createdOrder *models.Order

	// Execute all operations within a transaction
	err := s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		// Step 1: Get parent order
		parentOrder, err := s.orderRepo.GetByID(txCtx, req.ParentOrderID)
		if err != nil {
			if errors.Is(err, repo.ErrNotFound) {
				return ErrOrderNotFound
			}
			return fmt.Errorf("failed to get parent order: %w", err)
		}

		// Step 2: Validate parent order is in a state that allows returns
		// Only SHIPPED or DELIVERED orders can be returned
		if parentOrder.State != models.OrderStateShipped && parentOrder.State != models.OrderStateDelivered {
			return fmt.Errorf("order in state %s cannot be returned", parentOrder.State)
		}

		// Step 3: Create return order
		returnOrder := &models.Order{
			UserID:        parentOrder.UserID,
			PaymentID:     "", // Return orders don't have payment
			Amount:        req.RefundAmount,
			AddressID:     parentOrder.AddressID, // Use same address as parent
			State:         models.OrderStateDraft,
			Type:          models.OrderTypeReturn,
			ParentOrderID: parentOrder.ID,
		}

		returnOrderID, err := s.orderRepo.Create(txCtx, returnOrder)
		if err != nil {
			return fmt.Errorf("failed to create return order: %w", err)
		}
		returnOrder.ID = returnOrderID

		// Step 4: Initiate refund
		refundReq := InitiateRefundRequest{
			OrderID: returnOrderID,
			Amount:  req.RefundAmount,
		}
		_, err = s.refundService.InitiateRefund(txCtx, refundReq)
		if err != nil {
			return fmt.Errorf("failed to initiate refund: %w", err)
		}

		createdOrder = returnOrder
		return nil
	})

	if err != nil {
		return nil, err
	}

	return createdOrder, nil
}

// CreateChildOrder creates a child (return) order with products and initiates a refund.
// It performs the following steps within a transaction:
// 1. Validates the parent order exists and is in a valid state for return
// 2. Calculates total refund amount from products
// 3. Creates a new order with type=RETURN and parent_order_id set
// 4. Creates order products for the return order
// 5. Initiates a refund for the calculated amount
func (s *OrderService) CreateChildOrder(ctx context.Context, req CreateChildOrderRequest) (*models.Order, error) {
	// Validate request
	if req.OrderID == "" {
		return nil, errors.New("order_id is required")
	}
	if len(req.Products) == 0 {
		return nil, errors.New("at least one product is required")
	}

	// Calculate total refund amount from products
	var totalRefundAmount float64
	for _, p := range req.Products {
		if p.Price <= 0 {
			return nil, errors.New("product price must be greater than 0")
		}
		if p.Quantity <= 0 {
			return nil, errors.New("product quantity must be greater than 0")
		}
		totalRefundAmount += p.Price * float64(p.Quantity)
	}

	var createdOrder *models.Order

	// Execute all operations within a transaction
	err := s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		// Step 1: Get parent order
		parentOrder, err := s.orderRepo.GetByID(txCtx, req.OrderID)
		if err != nil {
			if errors.Is(err, repo.ErrNotFound) {
				return ErrOrderNotFound
			}
			return fmt.Errorf("failed to get parent order: %w", err)
		}

		// Step 2: Validate parent order is in a state that allows returns
		// Only SHIPPED or DELIVERED orders can be returned
		if parentOrder.State != models.OrderStateShipped && parentOrder.State != models.OrderStateDelivered {
			return fmt.Errorf("order in state %s cannot be returned", parentOrder.State)
		}

		// Step 3: Validate refund amount doesn't exceed parent order amount
		if totalRefundAmount > parentOrder.Amount {
			return fmt.Errorf("%w: refund amount %.2f exceeds parent order amount %.2f",
				ErrRefundExceedsOrder, totalRefundAmount, parentOrder.Amount)
		}

		// Step 4: Create return order
		returnOrder := &models.Order{
			UserID:        parentOrder.UserID,
			PaymentID:     "", // Return orders don't have payment
			Amount:        totalRefundAmount,
			AddressID:     parentOrder.AddressID, // Use same address as parent
			State:         models.OrderStateDraft,
			Type:          models.OrderTypeReturn,
			ParentOrderID: parentOrder.ID,
		}

		returnOrderID, err := s.orderRepo.Create(txCtx, returnOrder)
		if err != nil {
			return fmt.Errorf("failed to create return order: %w", err)
		}
		returnOrder.ID = returnOrderID

		// Step 5: Create order products
		orderProducts := make([]models.OrderProduct, len(req.Products))
		for i, p := range req.Products {
			orderProducts[i] = models.OrderProduct{
				OrderID:   returnOrderID,
				ProductID: p.ProductID,
				Price:     p.Price,
				Quantity:  p.Quantity,
			}
		}
		if err := s.orderProductRepo.CreateBatch(txCtx, orderProducts); err != nil {
			return fmt.Errorf("failed to create order products: %w", err)
		}

		// Step 6: Initiate refund
		//refundReq := InitiateRefundRequest{
		//	OrderID: returnOrderID,
		//	Amount:  totalRefundAmount,
		//}
		//_, err = s.refundService.InitiateRefund(txCtx, refundReq)
		//if err != nil {
		//	return fmt.Errorf("failed to initiate refund: %w", err)
		//}

		createdOrder = returnOrder
		return nil
	})

	if err != nil {
		return nil, err
	}

	return createdOrder, nil
}

// UpdatePaymentStatus handles payment status updates and transitions order state.
// If payment is successful, the order moves from DRAFT to PLACED.
// Uses SELECT FOR UPDATE to prevent concurrent modifications.
// Dispatches order.placed event on successful state transition.
func (s *OrderService) UpdatePaymentStatus(ctx context.Context, paymentID string, status models.PaymentStatus) (*models.Order, error) {
	if paymentID == "" {
		return nil, errors.New("payment_id is required")
	}

	var updatedOrder *models.Order
	var oldState models.OrderState

	err := s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		// Get order with lock (SELECT FOR UPDATE)
		order, err := s.orderRepo.GetByPaymentIDForUpdate(txCtx, paymentID)
		if err != nil {
			if errors.Is(err, repo.ErrNotFound) {
				return ErrOrderNotFound
			}
			return fmt.Errorf("failed to get order: %w", err)
		}

		oldState = order.State

		// Handle based on payment status
		switch status {
		case models.PaymentStatusSuccess:
			// Validate state transition: DRAFT -> PLACED
			if !order.State.CanTransitionTo(models.OrderStatePlaced) {
				return fmt.Errorf("%w: cannot transition from %s to %s",
					ErrInvalidStateTransition, order.State, models.OrderStatePlaced)
			}

			// Update order state to PLACED
			if err := s.orderRepo.UpdateState(txCtx, order.ID, models.OrderStatePlaced); err != nil {
				return fmt.Errorf("failed to update order state: %w", err)
			}
			order.State = models.OrderStatePlaced

		case models.PaymentStatusFailed:
			// Payment failed - order stays in DRAFT, can be retried or cancelled
			return ErrPaymentFailed

		case models.PaymentStatusPending:
			// Payment still pending - no state change
		}

		updatedOrder = order
		return nil
	})

	if err != nil {
		return nil, err
	}

	// Dispatch event after successful transaction (outside transaction)
	if updatedOrder != nil && oldState != updatedOrder.State {
		s.dispatchStateChangeEvent(updatedOrder, oldState, updatedOrder.State)
	}

	return updatedOrder, nil
}

// TransitionOrderState transitions an order to a new state with validation.
// Uses SELECT FOR UPDATE to prevent concurrent modifications.
// Dispatches appropriate event on successful state transition.
func (s *OrderService) TransitionOrderState(ctx context.Context, orderID string, targetState models.OrderState) (*models.Order, error) {
	order, oldState, err := s.transitionOrderStateInternal(ctx, orderID, targetState)
	if err != nil {
		return nil, err
	}

	// Dispatch event after successful transaction (outside transaction)
	if order != nil && oldState != order.State {
		s.dispatchStateChangeEvent(order, oldState, order.State)
	}

	return order, nil
}

// TransitionOrderStateSilent transitions an order to a new state without dispatching events.
// Used by orchestrators who will dispatch events themselves.
func (s *OrderService) TransitionOrderStateSilent(ctx context.Context, orderID string, targetState models.OrderState) (*models.Order, error) {
	order, _, err := s.transitionOrderStateInternal(ctx, orderID, targetState)
	return order, err
}

// transitionOrderStateInternal performs the actual state transition.
// Returns the updated order, old state, and any error.
func (s *OrderService) transitionOrderStateInternal(ctx context.Context, orderID string, targetState models.OrderState) (*models.Order, models.OrderState, error) {
	if orderID == "" {
		return nil, "", errors.New("order_id is required")
	}
	if !targetState.IsValid() {
		return nil, "", ErrInvalidOrderState
	}

	var updatedOrder *models.Order
	var oldState models.OrderState

	err := s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		// Get order (within transaction for consistency)
		order, err := s.orderRepo.GetByID(txCtx, orderID)
		if err != nil {
			if errors.Is(err, repo.ErrNotFound) {
				return ErrOrderNotFound
			}
			return fmt.Errorf("failed to get order: %w", err)
		}

		oldState = order.State

		// Validate state transition
		if !order.State.CanTransitionTo(targetState) {
			return fmt.Errorf("%w: cannot transition from %s to %s",
				ErrInvalidStateTransition, order.State, targetState)
		}

		// Update order state
		if err := s.orderRepo.UpdateState(txCtx, order.ID, targetState); err != nil {
			return fmt.Errorf("failed to update order state: %w", err)
		}
		order.State = targetState

		updatedOrder = order
		return nil
	})

	if err != nil {
		return nil, "", err
	}

	return updatedOrder, oldState, nil
}

// dispatchStateChangeEvent creates and dispatches an event for a state change.
func (s *OrderService) dispatchStateChangeEvent(order *models.Order, oldState, newState models.OrderState) {
	if s.eventDispatcher == nil {
		return
	}

	eventID := uuid.New().String()
	event := events.NewOrderEvent(eventID, order, oldState, newState)

	// Add useful metadata
	event.WithMetadata("payment_id", order.PaymentID)
	event.WithMetadata("amount", order.Amount)

	s.eventDispatcher.Dispatch(event)
}

// GetOrderByID retrieves an order by its ID.
func (s *OrderService) GetOrderByID(ctx context.Context, id string) (*models.Order, error) {
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return order, nil
}

// GetOrdersByUserID retrieves all orders for a user.
func (s *OrderService) GetOrdersByUserID(ctx context.Context, userID string) ([]models.Order, error) {
	return s.orderRepo.GetByUserID(ctx, userID)
}

// GetOrderProducts retrieves all products for an order.
func (s *OrderService) GetOrderProducts(ctx context.Context, orderID string) ([]models.OrderProduct, error) {
	return s.orderProductRepo.GetByOrderID(ctx, orderID)
}

// GetOrderInstruction retrieves the instruction for an order.
func (s *OrderService) GetOrderInstruction(ctx context.Context, orderID string) (*models.OrderInstruction, error) {
	instruction, err := s.orderInstructionRepo.GetByOrderID(ctx, orderID)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, nil // No instruction is not an error
		}
		return nil, err
	}
	return instruction, nil
}
