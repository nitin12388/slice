package client

import (
	"context"

	"slice/internal/models"
)

// InventoryClient defines the contract for inventory operations.
// This is an external service client interface.
type InventoryClient interface {
	// SoftAllocateInventory temporarily reserves inventory for an order.
	// Called during draft order creation. Can be released if order is cancelled.
	// Returns error if any product cannot be allocated.
	SoftAllocateInventory(ctx context.Context, orderID string, products []models.OrderProduct) error

	// HardAllocateInventory permanently allocates inventory for a confirmed order.
	// Called after payment is confirmed and order moves to CONFIRMED state.
	// Returns error if allocation fails.
	HardAllocateInventory(ctx context.Context, orderID string) error
}

