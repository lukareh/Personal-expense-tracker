package service

import (
	"context"
	"expense-tracker/internal/domain"
	"fmt"
	"time"
)

// expenseService implements domain.ExpenseService interface
type expenseService struct {
	repo domain.ExpenseRepository
}

// Ensure expenseService implements domain.ExpenseService
var _ domain.ExpenseService = (*expenseService)(nil)

// NewExpenseService creates a new expense service
func NewExpenseService(repo domain.ExpenseRepository) domain.ExpenseService {
	return &expenseService{
		repo: repo,
	}
}

// CreateExpense creates a new expense
func (s *expenseService) CreateExpense(ctx context.Context, req *domain.CreateExpenseRequest) (*domain.Expense, error) {
	// Validate the request
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Parse the date
	var expenseDate time.Time
	var err error
	if req.Date != "" {
		expenseDate, err = time.Parse("2006-01-02", req.Date)
		if err != nil {
			return nil, domain.ErrInvalidDate
		}
	} else {
		expenseDate = time.Now()
	}

	// Create the expense entity
	expense := &domain.Expense{
		UserID:      req.UserID,
		Title:       req.Title,
		Amount:      req.Amount,
		Category:    req.Category,
		Description: req.Description,
		Date:        expenseDate,
	}

	// Create in repository
	createdExpense, err := s.repo.Create(ctx, expense)
	if err != nil {
		return nil, fmt.Errorf("failed to create expense: %w", err)
	}

	return createdExpense, nil
}

// GetExpenseByID retrieves an expense by its ID
func (s *expenseService) GetExpenseByID(ctx context.Context, id int64) (*domain.Expense, error) {
	expense, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get expense: %w", err)
	}
	return expense, nil
}

// GetAllExpenses retrieves all expenses
func (s *expenseService) GetAllExpenses(ctx context.Context) ([]*domain.Expense, error) {
	expenses, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get all expenses: %w", err)
	}
	return expenses, nil
}

// GetExpensesByUserID retrieves all expenses for a specific user
func (s *expenseService) GetExpensesByUserID(ctx context.Context, userID string) ([]*domain.Expense, error) {
	if userID == "" {
		return nil, domain.ErrInvalidUserID
	}

	expenses, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get expenses by user: %w", err)
	}
	return expenses, nil
}

// UpdateExpense updates an existing expense (full update)
func (s *expenseService) UpdateExpense(ctx context.Context, id int64, req *domain.UpdateExpenseRequest) (*domain.Expense, error) {
	// Validate the request
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Check if expense exists
	existingExpense, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("expense not found: %w", err)
	}

	// Parse the date
	var expenseDate time.Time
	if req.Date != "" {
		expenseDate, err = time.Parse("2006-01-02", req.Date)
		if err != nil {
			return nil, domain.ErrInvalidDate
		}
	} else {
		expenseDate = existingExpense.Date
	}

	// Update the expense entity
	expense := &domain.Expense{
		ID:          id,
		UserID:      req.UserID,
		Title:       req.Title,
		Amount:      req.Amount,
		Category:    req.Category,
		Description: req.Description,
		Date:        expenseDate,
		CreatedAt:   existingExpense.CreatedAt,
	}

	// Update in repository
	updatedExpense, err := s.repo.Update(ctx, expense)
	if err != nil {
		return nil, fmt.Errorf("failed to update expense: %w", err)
	}

	return updatedExpense, nil
}

// PatchExpense partially updates an existing expense
func (s *expenseService) PatchExpense(ctx context.Context, id int64, req *domain.PatchExpenseRequest) (*domain.Expense, error) {
	// Validate the request
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Check if expense exists
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("expense not found: %w", err)
	}

	// Build updates map
	updates := make(map[string]interface{})

	if req.UserID != nil {
		updates["user_id"] = *req.UserID
	}
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Amount != nil {
		updates["amount"] = *req.Amount
	}
	if req.Category != nil {
		updates["category"] = *req.Category
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Date != nil {
		expenseDate, err := time.Parse("2006-01-02", *req.Date)
		if err != nil {
			return nil, domain.ErrInvalidDate
		}
		updates["date"] = expenseDate
	}

	// Patch in repository
	patchedExpense, err := s.repo.Patch(ctx, id, updates)
	if err != nil {
		return nil, fmt.Errorf("failed to patch expense: %w", err)
	}

	return patchedExpense, nil
}

// DeleteExpense deletes an expense by its ID
func (s *expenseService) DeleteExpense(ctx context.Context, id int64) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete expense: %w", err)
	}
	return nil
}
