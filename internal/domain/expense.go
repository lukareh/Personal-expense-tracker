package domain

import (
	"errors"
	"time"
)

// Expense represents a personal expense entity
type Expense struct {
	ID          int64     `json:"id"`
	UserID      string    `json:"user_id"`
	Title       string    `json:"title"`
	Amount      float64   `json:"amount"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateExpenseRequest represents the request to create a new expense
type CreateExpenseRequest struct {
	UserID      string  `json:"user_id"`
	Title       string  `json:"title"`
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Date        string  `json:"date"` // Format: YYYY-MM-DD
}

// UpdateExpenseRequest represents the request to update an expense
type UpdateExpenseRequest struct {
	UserID      string  `json:"user_id"`
	Title       string  `json:"title"`
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Date        string  `json:"date"` // Format: YYYY-MM-DD
}

// PatchExpenseRequest represents the request to partially update an expense
type PatchExpenseRequest struct {
	UserID      *string  `json:"user_id,omitempty"`
	Title       *string  `json:"title,omitempty"`
	Amount      *float64 `json:"amount,omitempty"`
	Category    *string  `json:"category,omitempty"`
	Description *string  `json:"description,omitempty"`
	Date        *string  `json:"date,omitempty"` // Format: YYYY-MM-DD
}

// Validation errors
var (
	ErrInvalidTitle    = errors.New("title is required and cannot be empty")
	ErrInvalidAmount   = errors.New("amount must be greater than 0")
	ErrInvalidCategory = errors.New("category is required and cannot be empty")
	ErrInvalidUserID   = errors.New("user_id is required and cannot be empty")
	ErrInvalidDate     = errors.New("date is invalid or in incorrect format (YYYY-MM-DD)")
)

// Validate validates the CreateExpenseRequest
func (r *CreateExpenseRequest) Validate() error {
	if r.UserID == "" {
		return ErrInvalidUserID
	}
	if r.Title == "" {
		return ErrInvalidTitle
	}
	if r.Amount <= 0 {
		return ErrInvalidAmount
	}
	if r.Category == "" {
		return ErrInvalidCategory
	}
	if r.Date != "" {
		if _, err := time.Parse("2006-01-02", r.Date); err != nil {
			return ErrInvalidDate
		}
	}
	return nil
}

// Validate validates the UpdateExpenseRequest
func (r *UpdateExpenseRequest) Validate() error {
	if r.UserID == "" {
		return ErrInvalidUserID
	}
	if r.Title == "" {
		return ErrInvalidTitle
	}
	if r.Amount <= 0 {
		return ErrInvalidAmount
	}
	if r.Category == "" {
		return ErrInvalidCategory
	}
	if r.Date != "" {
		if _, err := time.Parse("2006-01-02", r.Date); err != nil {
			return ErrInvalidDate
		}
	}
	return nil
}

// Validate validates the PatchExpenseRequest
func (r *PatchExpenseRequest) Validate() error {
	if r.Amount != nil && *r.Amount <= 0 {
		return ErrInvalidAmount
	}
	if r.Date != nil && *r.Date != "" {
		if _, err := time.Parse("2006-01-02", *r.Date); err != nil {
			return ErrInvalidDate
		}
	}
	return nil
}
