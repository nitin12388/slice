package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gorilla/mux"

	"slice/internal/service"
)

// UserHandler handles HTTP requests for user operations.
// It depends on the UserServicer interface, not a concrete implementation.
type UserHandler struct {
	svc service.UserServicer
}

// NewUserHandler creates a new UserHandler with the given service.
// This constructor enforces dependency injection of the service interface.
func NewUserHandler(svc service.UserServicer) *UserHandler {
	return &UserHandler{svc: svc}
}

// CreateUserRequest is the expected JSON body for creating a user.
type CreateUserRequest struct {
	Email       string `json:"email" example:"user@example.com"`
	Name        string `json:"name" example:"John Doe"`
	PhoneNumber string `json:"phone_number" example:"+1234567890"`
	Password    string `json:"password" example:"secretpassword123"`
}

// UserResponse is the JSON response for user data.
type UserResponse struct {
	ID          string `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Email       string `json:"email" example:"user@example.com"`
	Name        string `json:"name" example:"John Doe"`
	PhoneNumber string `json:"phone_number" example:"+1234567890"`
	CreatedAt   string `json:"created_at" example:"2024-01-09T10:30:00Z"`
	UpdatedAt   string `json:"updated_at" example:"2024-01-09T10:30:00Z"`
}

// ErrorResponse is the JSON response for errors.
type ErrorResponse struct {
	Error string `json:"error" example:"error message"`
}

// CreateUser handles POST /users
// @Summary Create a new user
// @Description Create a new user with email, name, phone number and password
// @Tags users
// @Accept json
// @Produce json
// @Param user body CreateUserRequest true "User to create"
// @Success 201 {object} UserResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		h.respondError(w, "email and password are required", http.StatusBadRequest)
		return
	}

	user, err := h.svc.CreateUser(ctx, req.Email, req.Name, req.PhoneNumber, req.Password)
	if err != nil {
		h.respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := UserResponse{
		ID:          user.ID,
		Email:       user.Email,
		Name:        user.Name,
		PhoneNumber: user.PhoneNumber,
		CreatedAt:   user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   user.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", "/users/"+user.ID)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

// GetUserByID handles GET /users/{id}
// @Summary Get user by ID
// @Description Get a user by their UUID
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User UUID"
// @Success 200 {object} UserResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		h.respondError(w, "invalid user id", http.StatusBadRequest)
		return
	}

	user, err := h.svc.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			h.respondError(w, "user not found", http.StatusNotFound)
			return
		}
		h.respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := UserResponse{
		ID:          user.ID,
		Email:       user.Email,
		Name:        user.Name,
		PhoneNumber: user.PhoneNumber,
		CreatedAt:   user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   user.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	h.respondJSON(w, resp, http.StatusOK)
}

// respondJSON writes a JSON response with the given status code.
func (h *UserHandler) respondJSON(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// respondError writes an error JSON response with the given status code.
func (h *UserHandler) respondError(w http.ResponseWriter, message string, status int) {
	h.respondJSON(w, ErrorResponse{Error: message}, status)
}
