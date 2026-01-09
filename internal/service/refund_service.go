package service

import (
	"context"
	"errors"
	"fmt"

	"slice/internal/models"
	"slice/internal/repo"
)

// Refund service errors
var (
	ErrRefundNotFound      = errors.New("refund not found")
	ErrInvalidRefundAmount = errors.New("invalid refund amount")
	ErrRefundExceedsOrder  = errors.New("refund amount exceeds order amount")
)

// InitiateRefundRequest contains data needed to initiate a refund.
type InitiateRefundRequest struct {
	OrderID string
	Amount  float64
}

// RefundServicer defines the contract for refund business operations.
type RefundServicer interface {
	InitiateRefund(ctx context.Context, req InitiateRefundRequest) (*models.Refund, error)
	GetRefundByID(ctx context.Context, id string) (*models.Refund, error)
	GetRefundsByOrderID(ctx context.Context, orderID string) ([]models.Refund, error)
}

// RefundService implements RefundServicer and coordinates refund-related business operations.
type RefundService struct {
	refundRepo repo.RefundRepository
	orderRepo  repo.OrderRepository
	txManager  *repo.TxManager
}

// NewRefundService creates a new RefundService with the given dependencies.
func NewRefundService(
	refundRepo repo.RefundRepository,
	orderRepo repo.OrderRepository,
	txManager *repo.TxManager,
) *RefundService {
	return &RefundService{
		refundRepo: refundRepo,
		orderRepo:  orderRepo,
		txManager:  txManager,
	}
}

// InitiateRefund validates the refund amount and creates a refund entry.
// It performs the following steps within a transaction:
// 1. Validates the refund amount (must be > 0)
// 2. Retrieves the order to validate the amount doesn't exceed order amount
// 3. Creates a refund entry with PENDING status
func (s *RefundService) InitiateRefund(ctx context.Context, req InitiateRefundRequest) (*models.Refund, error) {
	// Validate request
	if req.OrderID == "" {
		return nil, errors.New("order_id is required")
	}
	if req.Amount <= 0 {
		return nil, ErrInvalidRefundAmount
	}

	var createdRefund *models.Refund

	// Execute all operations within a transaction
	err := s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		// Get order to validate refund amount
		order, err := s.orderRepo.GetByID(txCtx, req.OrderID)
		if err != nil {
			if errors.Is(err, repo.ErrNotFound) {
				return ErrOrderNotFound
			}
			return fmt.Errorf("failed to get order: %w", err)
		}

		// Validate refund amount doesn't exceed order amount
		if req.Amount > order.Amount {
			return fmt.Errorf("%w: refund amount %.2f exceeds order amount %.2f",
				ErrRefundExceedsOrder, req.Amount, order.Amount)
		}

		// Create refund with PENDING status
		refund := &models.Refund{
			OrderID: req.OrderID,
			Amount:  req.Amount,
			Status:  models.RefundStatusPending,
		}

		refundID, err := s.refundRepo.Create(txCtx, refund)
		if err != nil {
			return fmt.Errorf("failed to create refund: %w", err)
		}
		refund.ID = refundID

		createdRefund = refund
		return nil
	})

	if err != nil {
		return nil, err
	}

	return createdRefund, nil
}

// GetRefundByID retrieves a refund by its ID.
func (s *RefundService) GetRefundByID(ctx context.Context, id string) (*models.Refund, error) {
	refund, err := s.refundRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, ErrRefundNotFound
		}
		return nil, err
	}
	return refund, nil
}

// GetRefundsByOrderID retrieves all refunds for an order.
func (s *RefundService) GetRefundsByOrderID(ctx context.Context, orderID string) ([]models.Refund, error) {
	return s.refundRepo.GetByOrderID(ctx, orderID)
}

