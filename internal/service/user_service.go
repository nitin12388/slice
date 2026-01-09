package service

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"

	"slice/internal/models"
	"slice/internal/repo"
)

// Common service errors
var (
	ErrInvalidInput = errors.New("invalid input")
	ErrUserNotFound = errors.New("user not found")
)

// UserServicer defines the contract for user business operations.
// This interface enables dependency inversion at the handler level.
type UserServicer interface {
	CreateUser(ctx context.Context, email, name, phoneNumber, password string) (*models.User, error)
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	UpdateUser(ctx context.Context, u *models.User) error
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

// UserService implements UserServicer and coordinates user-related business operations.
type UserService struct {
	repo      repo.UserRepository
	txManager *repo.TxManager
}

// NewUserService creates a new UserService with the given repository and transaction manager.
func NewUserService(r repo.UserRepository, txManager *repo.TxManager) *UserService {
	return &UserService{
		repo:      r,
		txManager: txManager,
	}
}

// CreateUser validates input, hashes the password, and creates a new user.
func (s *UserService) CreateUser(ctx context.Context, email, name, phoneNumber, password string) (*models.User, error) {
	if email == "" {
		return nil, errors.New("email is required")
	}
	if password == "" {
		return nil, errors.New("password is required")
	}

	// Hash the password
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u := &models.User{
		Email:        email,
		Name:         name,
		PhoneNumber:  phoneNumber,
		PasswordHash: string(hash),
	}

	id, err := s.repo.Create(ctx, u)
	if err != nil {
		return nil, err
	}

	u.ID = id
	return u, nil
}

// GetUserByID retrieves a user by their UUID.
func (s *UserService) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

// GetUserByEmail retrieves a user by their email address.
func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

// UpdateUser updates an existing user's information.
func (s *UserService) UpdateUser(ctx context.Context, u *models.User) error {
	if u.ID == "" {
		return ErrInvalidInput
	}

	err := s.txManager.WithTransaction(ctx, func(ctx context.Context) error {

		s.repo.Update(ctx, u)
		return nil
	})

	return err
}

// WithTransaction executes the given function within a database transaction.
// The transaction is automatically stored in the context, so all repository
// operations within fn will use the same transaction.
//
// Example usage:
//
//	err := userService.WithTransaction(ctx, func(txCtx context.Context) error {
//	    // All repo calls automatically use the transaction from context
//	    user, err := userService.GetUserByID(txCtx, userID)
//	    if err != nil {
//	        return err // triggers rollback
//	    }
//
//	    user.Name = "Updated Name"
//	    err = userService.UpdateUser(txCtx, user)
//	    if err != nil {
//	        return err // triggers rollback
//	    }
//
//	    // Can also call other services that use the same txCtx
//	    // orderService.CreateOrder(txCtx, order)
//
//	    return nil // triggers commit
//	})
func (s *UserService) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if s.txManager == nil {
		return errors.New("transaction manager not configured")
	}
	return s.txManager.WithTransaction(ctx, fn)
}
