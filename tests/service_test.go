package tests

import (
	"context"
	"errors"
	"expense-tracker/internal/domain"
	"expense-tracker/internal/service"
	"expense-tracker/tests/mocks"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestCreateExpense(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockExpenseRepository(ctrl)
	svc := service.NewExpenseService(mockRepo)

	t.Run("Success", func(t *testing.T) {
		req := &domain.CreateExpenseRequest{
			UserID:      "user123",
			Title:       "Groceries",
			Amount:      50.00,
			Category:    "Food",
			Description: "Weekly groceries",
			Date:        "2026-01-12",
		}

		expectedExpense := &domain.Expense{
			ID:          1,
			UserID:      req.UserID,
			Title:       req.Title,
			Amount:      req.Amount,
			Category:    req.Category,
			Description: req.Description,
			Date:        time.Date(2026, 1, 12, 0, 0, 0, 0, time.UTC),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		mockRepo.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			Return(expectedExpense, nil)

		result, err := svc.CreateExpense(context.Background(), req)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, expectedExpense.ID, result.ID)
		assert.Equal(t, expectedExpense.Title, result.Title)
	})

	t.Run("ValidationError_EmptyTitle", func(t *testing.T) {
		req := &domain.CreateExpenseRequest{
			UserID:   "user123",
			Title:    "",
			Amount:   50.00,
			Category: "Food",
		}

		result, err := svc.CreateExpense(context.Background(), req)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Equal(t, domain.ErrInvalidTitle, err)
	})

	t.Run("ValidationError_InvalidAmount", func(t *testing.T) {
		req := &domain.CreateExpenseRequest{
			UserID:   "user123",
			Title:    "Groceries",
			Amount:   -50.00,
			Category: "Food",
		}

		result, err := svc.CreateExpense(context.Background(), req)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Equal(t, domain.ErrInvalidAmount, err)
	})

	t.Run("RepositoryError", func(t *testing.T) {
		req := &domain.CreateExpenseRequest{
			UserID:   "user123",
			Title:    "Groceries",
			Amount:   50.00,
			Category: "Food",
			Date:     "2026-01-12",
		}

		mockRepo.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			Return(nil, errors.New("database error"))

		result, err := svc.CreateExpense(context.Background(), req)

		assert.Error(t, err)
		assert.Nil(t, result)
	})
}

func TestGetExpenseByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockExpenseRepository(ctrl)
	svc := service.NewExpenseService(mockRepo)

	t.Run("Success", func(t *testing.T) {
		expectedExpense := &domain.Expense{
			ID:       1,
			UserID:   "user123",
			Title:    "Groceries",
			Amount:   50.00,
			Category: "Food",
		}

		mockRepo.EXPECT().
			GetByID(gomock.Any(), int64(1)).
			Return(expectedExpense, nil)

		result, err := svc.GetExpenseByID(context.Background(), 1)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, expectedExpense.ID, result.ID)
	})

	t.Run("NotFound", func(t *testing.T) {
		mockRepo.EXPECT().
			GetByID(gomock.Any(), int64(999)).
			Return(nil, errors.New("expense not found"))

		result, err := svc.GetExpenseByID(context.Background(), 999)

		assert.Error(t, err)
		assert.Nil(t, result)
	})
}

func TestGetAllExpenses(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockExpenseRepository(ctrl)
	svc := service.NewExpenseService(mockRepo)

	t.Run("Success", func(t *testing.T) {
		expectedExpenses := []*domain.Expense{
			{ID: 1, UserID: "user123", Title: "Groceries", Amount: 50.00, Category: "Food"},
			{ID: 2, UserID: "user123", Title: "Gas", Amount: 30.00, Category: "Transport"},
		}

		mockRepo.EXPECT().
			GetAll(gomock.Any()).
			Return(expectedExpenses, nil)

		result, err := svc.GetAllExpenses(context.Background())

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Len(t, result, 2)
	})

	t.Run("EmptyList", func(t *testing.T) {
		mockRepo.EXPECT().
			GetAll(gomock.Any()).
			Return([]*domain.Expense{}, nil)

		result, err := svc.GetAllExpenses(context.Background())

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Len(t, result, 0)
	})
}

func TestUpdateExpense(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockExpenseRepository(ctrl)
	svc := service.NewExpenseService(mockRepo)

	t.Run("Success", func(t *testing.T) {
		existingExpense := &domain.Expense{
			ID:       1,
			UserID:   "user123",
			Title:    "Old Title",
			Amount:   50.00,
			Category: "Food",
			Date:     time.Now(),
		}

		req := &domain.UpdateExpenseRequest{
			UserID:      "user123",
			Title:       "New Title",
			Amount:      75.00,
			Category:    "Food",
			Description: "Updated description",
			Date:        "2026-01-12",
		}

		updatedExpense := &domain.Expense{
			ID:          1,
			UserID:      req.UserID,
			Title:       req.Title,
			Amount:      req.Amount,
			Category:    req.Category,
			Description: req.Description,
		}

		mockRepo.EXPECT().
			GetByID(gomock.Any(), int64(1)).
			Return(existingExpense, nil)

		mockRepo.EXPECT().
			Update(gomock.Any(), gomock.Any()).
			Return(updatedExpense, nil)

		result, err := svc.UpdateExpense(context.Background(), 1, req)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, req.Title, result.Title)
		assert.Equal(t, req.Amount, result.Amount)
	})

	t.Run("NotFound", func(t *testing.T) {
		req := &domain.UpdateExpenseRequest{
			UserID:   "user123",
			Title:    "New Title",
			Amount:   75.00,
			Category: "Food",
		}

		mockRepo.EXPECT().
			GetByID(gomock.Any(), int64(999)).
			Return(nil, errors.New("expense not found"))

		result, err := svc.UpdateExpense(context.Background(), 999, req)

		assert.Error(t, err)
		assert.Nil(t, result)
	})
}

func TestPatchExpense(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockExpenseRepository(ctrl)
	svc := service.NewExpenseService(mockRepo)

	t.Run("Success", func(t *testing.T) {
		existingExpense := &domain.Expense{
			ID:       1,
			UserID:   "user123",
			Title:    "Old Title",
			Amount:   50.00,
			Category: "Food",
		}

		newTitle := "Updated Title"
		newAmount := 75.00
		req := &domain.PatchExpenseRequest{
			Title:  &newTitle,
			Amount: &newAmount,
		}

		patchedExpense := &domain.Expense{
			ID:       1,
			UserID:   "user123",
			Title:    newTitle,
			Amount:   newAmount,
			Category: "Food",
		}

		mockRepo.EXPECT().
			GetByID(gomock.Any(), int64(1)).
			Return(existingExpense, nil)

		mockRepo.EXPECT().
			Patch(gomock.Any(), int64(1), gomock.Any()).
			Return(patchedExpense, nil)

		result, err := svc.PatchExpense(context.Background(), 1, req)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, newTitle, result.Title)
		assert.Equal(t, newAmount, result.Amount)
	})

	t.Run("NotFound", func(t *testing.T) {
		newTitle := "Updated Title"
		req := &domain.PatchExpenseRequest{
			Title: &newTitle,
		}

		mockRepo.EXPECT().
			GetByID(gomock.Any(), int64(999)).
			Return(nil, errors.New("expense not found"))

		result, err := svc.PatchExpense(context.Background(), 999, req)

		assert.Error(t, err)
		assert.Nil(t, result)
	})
}

func TestDeleteExpense(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockExpenseRepository(ctrl)
	svc := service.NewExpenseService(mockRepo)

	t.Run("Success", func(t *testing.T) {
		mockRepo.EXPECT().
			Delete(gomock.Any(), int64(1)).
			Return(nil)

		err := svc.DeleteExpense(context.Background(), 1)

		assert.NoError(t, err)
	})

	t.Run("NotFound", func(t *testing.T) {
		mockRepo.EXPECT().
			Delete(gomock.Any(), int64(999)).
			Return(errors.New("expense not found"))

		err := svc.DeleteExpense(context.Background(), 999)

		assert.Error(t, err)
	})
}
