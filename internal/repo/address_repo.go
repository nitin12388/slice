package repo

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"slice/internal/models"
)

// AddressRepository defines the contract for user address data access.
type AddressRepository interface {
	Create(ctx context.Context, addr *models.UserAddress) (string, error)
	GetByID(ctx context.Context, id string) (*models.UserAddress, error)
	GetByUserID(ctx context.Context, userID string) ([]models.UserAddress, error)
	Update(ctx context.Context, addr *models.UserAddress) error
	Delete(ctx context.Context, id string) error
}

// AddressRepo is the concrete implementation of AddressRepository.
type AddressRepo struct {
	db *sql.DB
}

// NewAddressRepo creates a new AddressRepo.
func NewAddressRepo(db *sql.DB) *AddressRepo {
	return &AddressRepo{db: db}
}

// getDB returns the transaction from context if present, otherwise returns the default db.
func (r *AddressRepo) getDB(ctx context.Context) DBTX {
	if tx := GetTxFromContext(ctx); tx != nil {
		return tx
	}
	return r.db
}

// Create inserts a new user address and returns the generated UUID.
func (r *AddressRepo) Create(ctx context.Context, addr *models.UserAddress) (string, error) {
	db := r.getDB(ctx)

	now := time.Now().UTC()
	query := `
		INSERT INTO user_addresses (user_id, lat, lng, city, address_text, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6, $7) 
		RETURNING id`

	var id string
	err := db.QueryRowContext(ctx, query, addr.UserID, addr.Lat, addr.Lng, addr.City, addr.AddressText, now, now).Scan(&id)
	if err != nil {
		return "", err
	}

	addr.ID = id
	addr.CreatedAt = now
	addr.UpdatedAt = now
	return id, nil
}

// GetByID retrieves an address by its UUID.
func (r *AddressRepo) GetByID(ctx context.Context, id string) (*models.UserAddress, error) {
	db := r.getDB(ctx)

	query := `SELECT id, user_id, lat, lng, city, address_text, created_at, updated_at 
			  FROM user_addresses WHERE id = $1`

	var addr models.UserAddress
	err := db.QueryRowContext(ctx, query, id).Scan(
		&addr.ID, &addr.UserID, &addr.Lat, &addr.Lng, &addr.City, &addr.AddressText, &addr.CreatedAt, &addr.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &addr, nil
}

// GetByUserID retrieves all addresses for a user.
func (r *AddressRepo) GetByUserID(ctx context.Context, userID string) ([]models.UserAddress, error) {
	db := r.getDB(ctx)

	query := `SELECT id, user_id, lat, lng, city, address_text, created_at, updated_at 
			  FROM user_addresses WHERE user_id = $1 ORDER BY created_at DESC`

	rows, err := db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addresses []models.UserAddress
	for rows.Next() {
		var addr models.UserAddress
		err := rows.Scan(&addr.ID, &addr.UserID, &addr.Lat, &addr.Lng, &addr.City, &addr.AddressText, &addr.CreatedAt, &addr.UpdatedAt)
		if err != nil {
			return nil, err
		}
		addresses = append(addresses, addr)
	}

	return addresses, rows.Err()
}

// Update modifies an existing address.
func (r *AddressRepo) Update(ctx context.Context, addr *models.UserAddress) error {
	db := r.getDB(ctx)

	now := time.Now().UTC()
	query := `
		UPDATE user_addresses 
		SET lat = $1, lng = $2, city = $3, address_text = $4, updated_at = $5 
		WHERE id = $6`

	result, err := db.ExecContext(ctx, query, addr.Lat, addr.Lng, addr.City, addr.AddressText, now, addr.ID)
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

	addr.UpdatedAt = now
	return nil
}

// Delete removes an address by ID.
func (r *AddressRepo) Delete(ctx context.Context, id string) error {
	db := r.getDB(ctx)

	query := `DELETE FROM user_addresses WHERE id = $1`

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

