package domain

import (
	"context"
)

// ExpenseRepository defines the interface for expense data operations
type ExpenseRepository interface {
	// Create creates a new expense
	Create(ctx context.Context, expense *Expense) (*Expense, error)

	// GetByID retrieves an expense by its ID
	GetByID(ctx context.Context, id int64) (*Expense, error)

	// GetAll retrieves all expenses
	GetAll(ctx context.Context) ([]*Expense, error)

	// GetByUserID retrieves all expenses for a specific user
	GetByUserID(ctx context.Context, userID string) ([]*Expense, error)

	// Update updates an existing expense (full update)
	Update(ctx context.Context, expense *Expense) (*Expense, error)

	// Patch partially updates an existing expense
	Patch(ctx context.Context, id int64, updates map[string]interface{}) (*Expense, error)

	// Delete deletes an expense by its ID
	Delete(ctx context.Context, id int64) error
}

// ExpenseService defines the business logic interface for expenses
type ExpenseService interface {
	// CreateExpense creates a new expense
	CreateExpense(ctx context.Context, req *CreateExpenseRequest) (*Expense, error)

	// GetExpenseByID retrieves an expense by its ID
	GetExpenseByID(ctx context.Context, id int64) (*Expense, error)

	// GetAllExpenses retrieves all expenses
	GetAllExpenses(ctx context.Context) ([]*Expense, error)

	// GetExpensesByUserID retrieves all expenses for a specific user
	GetExpensesByUserID(ctx context.Context, userID string) ([]*Expense, error)

	// UpdateExpense updates an existing expense (full update)
	UpdateExpense(ctx context.Context, id int64, req *UpdateExpenseRequest) (*Expense, error)

	// PatchExpense partially updates an existing expense
	PatchExpense(ctx context.Context, id int64, req *PatchExpenseRequest) (*Expense, error)

	// DeleteExpense deletes an expense by its ID
	DeleteExpense(ctx context.Context, id int64) error
}
