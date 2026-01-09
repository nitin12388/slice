package models

import "time"

// RefundStatus represents the status of a refund.
type RefundStatus string

const (
	RefundStatusSuccess RefundStatus = "SUCCESS"
	RefundStatusFailure RefundStatus = "FAILURE"
	RefundStatusPending RefundStatus = "PENDING"
)

// ValidRefundStatuses contains all valid refund statuses.
var ValidRefundStatuses = []RefundStatus{
	RefundStatusSuccess,
	RefundStatusFailure,
	RefundStatusPending,
}

// IsValid checks if the refund status is valid.
func (s RefundStatus) IsValid() bool {
	for _, valid := range ValidRefundStatuses {
		if s == valid {
			return true
		}
	}
	return false
}

// Refund represents a refund transaction.
type Refund struct {
	ID        string       `json:"id"`
	Amount    float64      `json:"amount"`
	OrderID   string       `json:"order_id"`
	Status    RefundStatus `json:"status"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

