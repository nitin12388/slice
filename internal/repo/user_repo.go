package repo

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"slice/internal/models"
)

// ErrNotFound is returned when a requested entity does not exist.
var ErrNotFound = errors.New("not found")

// UserRepository defines the contract for user data access.
// This interface enables dependency inversion - high-level modules
// depend on this abstraction rather than concrete implementations.
type UserRepository interface {
	Create(ctx context.Context, u *models.User) (string, error)
	GetByID(ctx context.Context, id string) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	Update(ctx context.Context, u *models.User) error
}

// UserRepo is the concrete implementation of UserRepository using PostgreSQL.
// It automatically detects if a transaction is present in the context and uses it,
// otherwise falls back to the default database connection.
type UserRepo struct {
	db *sql.DB
}

// NewUserRepo creates a new UserRepo with the given database connection.
func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

// getDB returns the transaction from context if present, otherwise returns the default db.
// This is the key method that enables transparent transaction support.
func (r *UserRepo) getDB(ctx context.Context) DBTX {
	if tx := GetTxFromContext(ctx); tx != nil {
		return tx
	}
	return r.db
}

// Create inserts a new user and returns the generated UUID.
func (r *UserRepo) Create(ctx context.Context, u *models.User) (string, error) {
	db := r.getDB(ctx)

	now := time.Now().UTC()
	query := `
		INSERT INTO users (email, name, phone_number, password_hash, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6) 
		RETURNING id`

	var id string
	err := db.QueryRowContext(ctx, query, u.Email, u.Name, u.PhoneNumber, u.PasswordHash, now, now).Scan(&id)
	if err != nil {
		return "", err
	}

	u.ID = id
	u.CreatedAt = now
	u.UpdatedAt = now
	return id, nil
}

// GetByID retrieves a user by their UUID.
func (r *UserRepo) GetByID(ctx context.Context, id string) (*models.User, error) {
	db := r.getDB(ctx)

	query := `SELECT id, email, name, phone_number, password_hash, created_at, updated_at FROM users WHERE id = $1`

	var u models.User
	err := db.QueryRowContext(ctx, query, id).Scan(
		&u.ID, &u.Email, &u.Name, &u.PhoneNumber, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

// GetByEmail retrieves a user by their email address.
func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	db := r.getDB(ctx)

	query := `SELECT id, email, name, phone_number, password_hash, created_at, updated_at FROM users WHERE email = $1`

	var u models.User
	err := db.QueryRowContext(ctx, query, email).Scan(
		&u.ID, &u.Email, &u.Name, &u.PhoneNumber, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

// Update modifies an existing user's data.
func (r *UserRepo) Update(ctx context.Context, u *models.User) error {
	db := r.getDB(ctx)

	now := time.Now().UTC()
	query := `
		UPDATE users 
		SET email = $1, name = $2, phone_number = $3, password_hash = $4, updated_at = $5 
		WHERE id = $6`

	result, err := db.ExecContext(ctx, query, u.Email, u.Name, u.PhoneNumber, u.PasswordHash, now, u.ID)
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

	u.UpdatedAt = now
	return nil
}
