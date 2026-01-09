package repo

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"slice/internal/models"
)

// RefundRepository defines the contract for refund data access.
type RefundRepository interface {
	Create(ctx context.Context, refund *models.Refund) (string, error)
	GetByID(ctx context.Context, id string) (*models.Refund, error)
	GetByOrderID(ctx context.Context, orderID string) ([]models.Refund, error)
	Update(ctx context.Context, refund *models.Refund) error
	UpdateStatus(ctx context.Context, id string, status models.RefundStatus) error
}

// RefundRepo is the concrete implementation of RefundRepository.
type RefundRepo struct {
	db *sql.DB
}

// NewRefundRepo creates a new RefundRepo.
func NewRefundRepo(db *sql.DB) *RefundRepo {
	return &RefundRepo{db: db}
}

// getDB returns the transaction from context if present, otherwise returns the default db.
func (r *RefundRepo) getDB(ctx context.Context) DBTX {
	if tx := GetTxFromContext(ctx); tx != nil {
		return tx
	}
	return r.db
}

// Create inserts a new refund and returns the generated UUID.
func (r *RefundRepo) Create(ctx context.Context, refund *models.Refund) (string, error) {
	db := r.getDB(ctx)

	now := time.Now().UTC()
	query := `
		INSERT INTO refunds (amount, order_id, status, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5) 
		RETURNING id`

	var id string
	err := db.QueryRowContext(ctx, query, refund.Amount, refund.OrderID, refund.Status, now, now).Scan(&id)
	if err != nil {
		return "", err
	}

	refund.ID = id
	refund.CreatedAt = now
	refund.UpdatedAt = now
	return id, nil
}

// GetByID retrieves a refund by its UUID.
func (r *RefundRepo) GetByID(ctx context.Context, id string) (*models.Refund, error) {
	db := r.getDB(ctx)

	query := `SELECT id, amount, order_id, status, created_at, updated_at 
			  FROM refunds WHERE id = $1`

	var refund models.Refund
	err := db.QueryRowContext(ctx, query, id).Scan(
		&refund.ID, &refund.Amount, &refund.OrderID, &refund.Status, &refund.CreatedAt, &refund.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &refund, nil
}

// GetByOrderID retrieves all refunds for an order.
func (r *RefundRepo) GetByOrderID(ctx context.Context, orderID string) ([]models.Refund, error) {
	db := r.getDB(ctx)

	query := `SELECT id, amount, order_id, status, created_at, updated_at 
			  FROM refunds WHERE order_id = $1 ORDER BY created_at DESC`

	rows, err := db.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var refunds []models.Refund
	for rows.Next() {
		var refund models.Refund
		err := rows.Scan(&refund.ID, &refund.Amount, &refund.OrderID, &refund.Status, &refund.CreatedAt, &refund.UpdatedAt)
		if err != nil {
			return nil, err
		}
		refunds = append(refunds, refund)
	}

	return refunds, rows.Err()
}

// Update modifies an existing refund.
func (r *RefundRepo) Update(ctx context.Context, refund *models.Refund) error {
	db := r.getDB(ctx)

	now := time.Now().UTC()
	query := `
		UPDATE refunds 
		SET amount = $1, status = $2, updated_at = $3 
		WHERE id = $4`

	result, err := db.ExecContext(ctx, query, refund.Amount, refund.Status, now, refund.ID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	refund.UpdatedAt = now
	return nil
}

// UpdateStatus updates only the status of a refund.
func (r *RefundRepo) UpdateStatus(ctx context.Context, id string, status models.RefundStatus) error {
	db := r.getDB(ctx)

	now := time.Now().UTC()
	query := `UPDATE refunds SET status = $1, updated_at = $2 WHERE id = $3`

	result, err := db.ExecContext(ctx, query, status, now, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

