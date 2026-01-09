package repo

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"slice/internal/models"
)

// OrderRepository defines the contract for order data access.
type OrderRepository interface {
	Create(ctx context.Context, order *models.Order) (string, error)
	GetByID(ctx context.Context, id string) (*models.Order, error)
	GetByPaymentIDForUpdate(ctx context.Context, paymentID string) (*models.Order, error)
	GetByUserID(ctx context.Context, userID string) ([]models.Order, error)
	Update(ctx context.Context, order *models.Order) error
	UpdateState(ctx context.Context, id string, state models.OrderState) error
}

// OrderProductRepository defines the contract for order product data access.
type OrderProductRepository interface {
	Create(ctx context.Context, product *models.OrderProduct) (string, error)
	CreateBatch(ctx context.Context, products []models.OrderProduct) error
	GetByOrderID(ctx context.Context, orderID string) ([]models.OrderProduct, error)
	Delete(ctx context.Context, id string) error
	DeleteByOrderID(ctx context.Context, orderID string) error
}

// OrderInstructionRepository defines the contract for order instruction data access.
type OrderInstructionRepository interface {
	Create(ctx context.Context, instruction *models.OrderInstruction) (string, error)
	GetByOrderID(ctx context.Context, orderID string) (*models.OrderInstruction, error)
	Update(ctx context.Context, instruction *models.OrderInstruction) error
	DeleteByOrderID(ctx context.Context, orderID string) error
}

// OrderRepo is the concrete implementation of OrderRepository.
type OrderRepo struct {
	db *sql.DB
}

// NewOrderRepo creates a new OrderRepo.
func NewOrderRepo(db *sql.DB) *OrderRepo {
	return &OrderRepo{db: db}
}

// getDB returns the transaction from context if present, otherwise returns the default db.
func (r *OrderRepo) getDB(ctx context.Context) DBTX {
	if tx := GetTxFromContext(ctx); tx != nil {
		return tx
	}
	return r.db
}

// Create inserts a new order and returns the generated UUID.
func (r *OrderRepo) Create(ctx context.Context, order *models.Order) (string, error) {
	db := r.getDB(ctx)

	now := time.Now().UTC()
	query := `
		INSERT INTO orders (user_id, payment_id, amount, address_id, state, type, parent_order_id, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) 
		RETURNING id`

	var id string
	var paymentID, addressID, parentOrderID interface{}
	if order.PaymentID != "" {
		paymentID = order.PaymentID
	}
	if order.AddressID != "" {
		addressID = order.AddressID
	}
	if order.ParentOrderID != "" {
		parentOrderID = order.ParentOrderID
	}

	// Default to DELIVERY if type is not set
	orderType := order.Type
	if orderType == "" {
		orderType = models.OrderTypeDelivery
	}

	err := db.QueryRowContext(ctx, query, order.UserID, paymentID, order.Amount, addressID, order.State, orderType, parentOrderID, now, now).Scan(&id)
	if err != nil {
		return "", err
	}

	order.ID = id
	order.CreatedAt = now
	order.UpdatedAt = now
	return id, nil
}

// GetByID retrieves an order by its UUID.
func (r *OrderRepo) GetByID(ctx context.Context, id string) (*models.Order, error) {
	db := r.getDB(ctx)

	query := `SELECT id, user_id, payment_id, amount, address_id, state, type, parent_order_id, created_at, updated_at 
			  FROM orders WHERE id = $1`

	var order models.Order
	var paymentID, addressID, parentOrderID sql.NullString
	err := db.QueryRowContext(ctx, query, id).Scan(
		&order.ID, &order.UserID, &paymentID, &order.Amount, &addressID, &order.State, &order.Type, &parentOrderID, &order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if paymentID.Valid {
		order.PaymentID = paymentID.String
	}
	if addressID.Valid {
		order.AddressID = addressID.String
	}
	if parentOrderID.Valid {
		order.ParentOrderID = parentOrderID.String
	}

	return &order, nil
}

// GetByPaymentIDForUpdate retrieves an order by payment ID with a row-level lock.
// This uses SELECT FOR UPDATE to prevent concurrent modifications.
// MUST be called within a transaction.
func (r *OrderRepo) GetByPaymentIDForUpdate(ctx context.Context, paymentID string) (*models.Order, error) {
	db := r.getDB(ctx)

	query := `SELECT id, user_id, payment_id, amount, address_id, state, type, parent_order_id, created_at, updated_at 
			  FROM orders WHERE payment_id = $1 FOR UPDATE`

	var order models.Order
	var paymentIDVal, addressID, parentOrderID sql.NullString
	err := db.QueryRowContext(ctx, query, paymentID).Scan(
		&order.ID, &order.UserID, &paymentIDVal, &order.Amount, &addressID, &order.State, &order.Type, &parentOrderID, &order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if paymentIDVal.Valid {
		order.PaymentID = paymentIDVal.String
	}
	if addressID.Valid {
		order.AddressID = addressID.String
	}
	if parentOrderID.Valid {
		order.ParentOrderID = parentOrderID.String
	}

	return &order, nil
}

// GetByUserID retrieves all orders for a user.
func (r *OrderRepo) GetByUserID(ctx context.Context, userID string) ([]models.Order, error) {
	db := r.getDB(ctx)

	query := `SELECT id, user_id, payment_id, amount, address_id, state, type, parent_order_id, created_at, updated_at 
			  FROM orders WHERE user_id = $1 ORDER BY created_at DESC`

	rows, err := db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var order models.Order
		var paymentID, addressID, parentOrderID sql.NullString
		err := rows.Scan(&order.ID, &order.UserID, &paymentID, &order.Amount, &addressID, &order.State, &order.Type, &parentOrderID, &order.CreatedAt, &order.UpdatedAt)
		if err != nil {
			return nil, err
		}
		if paymentID.Valid {
			order.PaymentID = paymentID.String
		}
		if addressID.Valid {
			order.AddressID = addressID.String
		}
		if parentOrderID.Valid {
			order.ParentOrderID = parentOrderID.String
		}
		orders = append(orders, order)
	}

	return orders, rows.Err()
}

// Update modifies an existing order.
func (r *OrderRepo) Update(ctx context.Context, order *models.Order) error {
	db := r.getDB(ctx)

	now := time.Now().UTC()
	query := `
		UPDATE orders 
		SET payment_id = $1, amount = $2, address_id = $3, state = $4, type = $5, parent_order_id = $6, updated_at = $7 
		WHERE id = $8`

	var paymentID, addressID, parentOrderID interface{}
	if order.PaymentID != "" {
		paymentID = order.PaymentID
	}
	if order.AddressID != "" {
		addressID = order.AddressID
	}
	if order.ParentOrderID != "" {
		parentOrderID = order.ParentOrderID
	}

	// Default to DELIVERY if type is not set
	orderType := order.Type
	if orderType == "" {
		orderType = models.OrderTypeDelivery
	}

	result, err := db.ExecContext(ctx, query, paymentID, order.Amount, addressID, order.State, orderType, parentOrderID, now, order.ID)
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

	order.UpdatedAt = now
	return nil
}

// UpdateState updates only the state of an order.
func (r *OrderRepo) UpdateState(ctx context.Context, id string, state models.OrderState) error {
	db := r.getDB(ctx)

	now := time.Now().UTC()
	query := `UPDATE orders SET state = $1, updated_at = $2 WHERE id = $3`

	result, err := db.ExecContext(ctx, query, state, now, id)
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

// OrderProductRepo is the concrete implementation of OrderProductRepository.
type OrderProductRepo struct {
	db *sql.DB
}

// NewOrderProductRepo creates a new OrderProductRepo.
func NewOrderProductRepo(db *sql.DB) *OrderProductRepo {
	return &OrderProductRepo{db: db}
}

// getDB returns the transaction from context if present, otherwise returns the default db.
func (r *OrderProductRepo) getDB(ctx context.Context) DBTX {
	if tx := GetTxFromContext(ctx); tx != nil {
		return tx
	}
	return r.db
}

// Create inserts a new order product and returns the generated UUID.
func (r *OrderProductRepo) Create(ctx context.Context, product *models.OrderProduct) (string, error) {
	db := r.getDB(ctx)

	now := time.Now().UTC()
	query := `
		INSERT INTO order_products (order_id, product_id, price, quantity, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6) 
		RETURNING id`

	var id string
	err := db.QueryRowContext(ctx, query, product.OrderID, product.ProductID, product.Price, product.Quantity, now, now).Scan(&id)
	if err != nil {
		return "", err
	}

	product.ID = id
	product.CreatedAt = now
	product.UpdatedAt = now
	return id, nil
}

// CreateBatch inserts multiple order products.
func (r *OrderProductRepo) CreateBatch(ctx context.Context, products []models.OrderProduct) error {
	db := r.getDB(ctx)

	now := time.Now().UTC()
	query := `
		INSERT INTO order_products (order_id, product_id, price, quantity, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6)`

	for i := range products {
		_, err := db.ExecContext(ctx, query, products[i].OrderID, products[i].ProductID, products[i].Price, products[i].Quantity, now, now)
		if err != nil {
			return err
		}
		products[i].CreatedAt = now
		products[i].UpdatedAt = now
	}

	return nil
}

// GetByOrderID retrieves all products for an order.
func (r *OrderProductRepo) GetByOrderID(ctx context.Context, orderID string) ([]models.OrderProduct, error) {
	db := r.getDB(ctx)

	query := `SELECT id, order_id, product_id, price, quantity, created_at, updated_at 
			  FROM order_products WHERE order_id = $1`

	rows, err := db.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.OrderProduct
	for rows.Next() {
		var p models.OrderProduct
		err := rows.Scan(&p.ID, &p.OrderID, &p.ProductID, &p.Price, &p.Quantity, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	return products, rows.Err()
}

// Delete removes an order product by ID.
func (r *OrderProductRepo) Delete(ctx context.Context, id string) error {
	db := r.getDB(ctx)

	query := `DELETE FROM order_products WHERE id = $1`

	result, err := db.ExecContext(ctx, query, id)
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

// DeleteByOrderID removes all products for an order.
func (r *OrderProductRepo) DeleteByOrderID(ctx context.Context, orderID string) error {
	db := r.getDB(ctx)

	query := `DELETE FROM order_products WHERE order_id = $1`
	_, err := db.ExecContext(ctx, query, orderID)
	return err
}

// OrderInstructionRepo is the concrete implementation of OrderInstructionRepository.
type OrderInstructionRepo struct {
	db *sql.DB
}

// NewOrderInstructionRepo creates a new OrderInstructionRepo.
func NewOrderInstructionRepo(db *sql.DB) *OrderInstructionRepo {
	return &OrderInstructionRepo{db: db}
}

// getDB returns the transaction from context if present, otherwise returns the default db.
func (r *OrderInstructionRepo) getDB(ctx context.Context) DBTX {
	if tx := GetTxFromContext(ctx); tx != nil {
		return tx
	}
	return r.db
}

// Create inserts a new order instruction and returns the generated UUID.
func (r *OrderInstructionRepo) Create(ctx context.Context, instruction *models.OrderInstruction) (string, error) {
	db := r.getDB(ctx)

	now := time.Now().UTC()
	query := `
		INSERT INTO order_instructions (order_id, instructions, created_at, updated_at) 
		VALUES ($1, $2, $3, $4) 
		RETURNING id`

	var id string
	err := db.QueryRowContext(ctx, query, instruction.OrderID, instruction.Instructions, now, now).Scan(&id)
	if err != nil {
		return "", err
	}

	instruction.ID = id
	instruction.CreatedAt = now
	instruction.UpdatedAt = now
	return id, nil
}

// GetByOrderID retrieves the instruction for an order.
func (r *OrderInstructionRepo) GetByOrderID(ctx context.Context, orderID string) (*models.OrderInstruction, error) {
	db := r.getDB(ctx)

	query := `SELECT id, order_id, instructions, created_at, updated_at 
			  FROM order_instructions WHERE order_id = $1`

	var instruction models.OrderInstruction
	err := db.QueryRowContext(ctx, query, orderID).Scan(
		&instruction.ID, &instruction.OrderID, &instruction.Instructions, &instruction.CreatedAt, &instruction.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &instruction, nil
}

// Update modifies an existing order instruction.
func (r *OrderInstructionRepo) Update(ctx context.Context, instruction *models.OrderInstruction) error {
	db := r.getDB(ctx)

	now := time.Now().UTC()
	query := `UPDATE order_instructions SET instructions = $1, updated_at = $2 WHERE id = $3`

	result, err := db.ExecContext(ctx, query, instruction.Instructions, now, instruction.ID)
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

	instruction.UpdatedAt = now
	return nil
}

// DeleteByOrderID removes the instruction for an order.
func (r *OrderInstructionRepo) DeleteByOrderID(ctx context.Context, orderID string) error {
	db := r.getDB(ctx)

	query := `DELETE FROM order_instructions WHERE order_id = $1`
	_, err := db.ExecContext(ctx, query, orderID)
	return err
}
