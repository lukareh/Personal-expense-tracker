package repository

import (
	"context"
	"database/sql"
	"errors"
	"expense-tracker/internal/domain"
	"fmt"
	"strings"
	"time"
)

// PostgresRepository implements domain.ExpenseRepository for PostgreSQL
type PostgresRepository struct {
	db *sql.DB
}

// Ensure PostgresRepository implements domain.ExpenseRepository
var _ domain.ExpenseRepository = (*PostgresRepository)(nil)

// NewPostgresRepository creates a new PostgreSQL repository
func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{
		db: db,
	}
}

// Create creates a new expense
func (r *PostgresRepository) Create(ctx context.Context, expense *domain.Expense) (*domain.Expense, error) {
	query := `
		INSERT INTO expenses (user_id, title, amount, category, description, date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`

	now := time.Now()
	err := r.db.QueryRowContext(
		ctx,
		query,
		expense.UserID,
		expense.Title,
		expense.Amount,
		expense.Category,
		expense.Description,
		expense.Date,
		now,
		now,
	).Scan(&expense.ID, &expense.CreatedAt, &expense.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create expense: %w", err)
	}

	return expense, nil
}

// GetByID retrieves an expense by its ID
func (r *PostgresRepository) GetByID(ctx context.Context, id int64) (*domain.Expense, error) {
	query := `
		SELECT id, user_id, title, amount, category, description, date, created_at, updated_at
		FROM expenses
		WHERE id = $1
	`

	expense := &domain.Expense{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&expense.ID,
		&expense.UserID,
		&expense.Title,
		&expense.Amount,
		&expense.Category,
		&expense.Description,
		&expense.Date,
		&expense.CreatedAt,
		&expense.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("expense not found")
		}
		return nil, fmt.Errorf("failed to get expense: %w", err)
	}

	return expense, nil
}

// GetAll retrieves all expenses
func (r *PostgresRepository) GetAll(ctx context.Context) ([]*domain.Expense, error) {
	query := `
		SELECT id, user_id, title, amount, category, description, date, created_at, updated_at
		FROM expenses
		ORDER BY date DESC, created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all expenses: %w", err)
	}
	defer rows.Close()

	var expenses []*domain.Expense
	for rows.Next() {
		expense := &domain.Expense{}
		err := rows.Scan(
			&expense.ID,
			&expense.UserID,
			&expense.Title,
			&expense.Amount,
			&expense.Category,
			&expense.Description,
			&expense.Date,
			&expense.CreatedAt,
			&expense.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan expense: %w", err)
		}
		expenses = append(expenses, expense)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating expenses: %w", err)
	}

	return expenses, nil
}

// GetByUserID retrieves all expenses for a specific user
func (r *PostgresRepository) GetByUserID(ctx context.Context, userID string) ([]*domain.Expense, error) {
	query := `
		SELECT id, user_id, title, amount, category, description, date, created_at, updated_at
		FROM expenses
		WHERE user_id = $1
		ORDER BY date DESC, created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get expenses by user: %w", err)
	}
	defer rows.Close()

	var expenses []*domain.Expense
	for rows.Next() {
		expense := &domain.Expense{}
		err := rows.Scan(
			&expense.ID,
			&expense.UserID,
			&expense.Title,
			&expense.Amount,
			&expense.Category,
			&expense.Description,
			&expense.Date,
			&expense.CreatedAt,
			&expense.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan expense: %w", err)
		}
		expenses = append(expenses, expense)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating expenses: %w", err)
	}

	return expenses, nil
}

// Update updates an existing expense (full update)
func (r *PostgresRepository) Update(ctx context.Context, expense *domain.Expense) (*domain.Expense, error) {
	query := `
		UPDATE expenses
		SET user_id = $1, title = $2, amount = $3, category = $4, description = $5, date = $6, updated_at = $7
		WHERE id = $8
		RETURNING updated_at
	`

	now := time.Now()
	err := r.db.QueryRowContext(
		ctx,
		query,
		expense.UserID,
		expense.Title,
		expense.Amount,
		expense.Category,
		expense.Description,
		expense.Date,
		now,
		expense.ID,
	).Scan(&expense.UpdatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("expense not found")
		}
		return nil, fmt.Errorf("failed to update expense: %w", err)
	}

	return expense, nil
}

// Patch partially updates an existing expense
func (r *PostgresRepository) Patch(ctx context.Context, id int64, updates map[string]interface{}) (*domain.Expense, error) {
	if len(updates) == 0 {
		return r.GetByID(ctx, id)
	}

	// Build dynamic update query
	var setClauses []string
	var args []interface{}
	argPosition := 1

	for key, value := range updates {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", key, argPosition))
		args = append(args, value)
		argPosition++
	}

	// Add updated_at
	setClauses = append(setClauses, fmt.Sprintf("updated_at = $%d", argPosition))
	args = append(args, time.Now())
	argPosition++

	// Add id for WHERE clause
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE expenses
		SET %s
		WHERE id = $%d
	`, strings.Join(setClauses, ", "), argPosition)

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to patch expense: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return nil, fmt.Errorf("expense not found")
	}

	// Retrieve the updated expense
	return r.GetByID(ctx, id)
}

// Delete deletes an expense by its ID
func (r *PostgresRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM expenses WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete expense: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("expense not found")
	}

	return nil
}
