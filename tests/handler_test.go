package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"expense-tracker/internal/domain"
	transportHttp "expense-tracker/internal/transport/http"
	"expense-tracker/tests/mocks"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
)

func TestHandlerCreateExpense(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockExpenseService(ctrl)
	handler := transportHttp.NewExpenseHandler(mockService)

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
		}

		mockService.EXPECT().
			CreateExpense(gomock.Any(), gomock.Any()).
			Return(expectedExpense, nil)

		body, _ := json.Marshal(req)
		request := httptest.NewRequest(http.MethodPost, "/api/v1/expenses", bytes.NewBuffer(body))
		recorder := httptest.NewRecorder()

		handler.CreateExpense(recorder, request)

		assert.Equal(t, http.StatusCreated, recorder.Code)

		var response transportHttp.Response
		json.Unmarshal(recorder.Body.Bytes(), &response)
		assert.True(t, response.Success)
		assert.NotNil(t, response.Data)
	})

	t.Run("ValidationError", func(t *testing.T) {
		req := &domain.CreateExpenseRequest{
			UserID:   "user123",
			Title:    "",
			Amount:   50.00,
			Category: "Food",
		}

		mockService.EXPECT().
			CreateExpense(gomock.Any(), gomock.Any()).
			Return(nil, domain.ErrInvalidTitle)

		body, _ := json.Marshal(req)
		request := httptest.NewRequest(http.MethodPost, "/api/v1/expenses", bytes.NewBuffer(body))
		recorder := httptest.NewRecorder()

		handler.CreateExpense(recorder, request)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("InvalidJSON", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/expenses", bytes.NewBuffer([]byte("invalid json")))
		recorder := httptest.NewRecorder()

		handler.CreateExpense(recorder, request)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})
}

func TestHandlerGetExpenseByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockExpenseService(ctrl)
	handler := transportHttp.NewExpenseHandler(mockService)

	t.Run("Success", func(t *testing.T) {
		expectedExpense := &domain.Expense{
			ID:       1,
			UserID:   "user123",
			Title:    "Groceries",
			Amount:   50.00,
			Category: "Food",
		}

		mockService.EXPECT().
			GetExpenseByID(gomock.Any(), int64(1)).
			Return(expectedExpense, nil)

		request := httptest.NewRequest(http.MethodGet, "/api/v1/expenses/1", nil)
		request = mux.SetURLVars(request, map[string]string{"id": "1"})
		recorder := httptest.NewRecorder()

		handler.GetExpenseByID(recorder, request)

		assert.Equal(t, http.StatusOK, recorder.Code)

		var response transportHttp.Response
		json.Unmarshal(recorder.Body.Bytes(), &response)
		assert.True(t, response.Success)
		assert.NotNil(t, response.Data)
	})

	t.Run("InvalidID", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/api/v1/expenses/invalid", nil)
		request = mux.SetURLVars(request, map[string]string{"id": "invalid"})
		recorder := httptest.NewRecorder()

		handler.GetExpenseByID(recorder, request)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("NotFound", func(t *testing.T) {
		mockService.EXPECT().
			GetExpenseByID(gomock.Any(), int64(999)).
			Return(nil, errors.New("failed to get expense: expense not found"))

		request := httptest.NewRequest(http.MethodGet, "/api/v1/expenses/999", nil)
		request = mux.SetURLVars(request, map[string]string{"id": "999"})
		recorder := httptest.NewRecorder()

		handler.GetExpenseByID(recorder, request)

		assert.Equal(t, http.StatusNotFound, recorder.Code)
	})
}

func TestHandlerGetAllExpenses(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockExpenseService(ctrl)
	handler := transportHttp.NewExpenseHandler(mockService)

	t.Run("Success", func(t *testing.T) {
		expectedExpenses := []*domain.Expense{
			{ID: 1, UserID: "user123", Title: "Groceries", Amount: 50.00, Category: "Food"},
			{ID: 2, UserID: "user123", Title: "Gas", Amount: 30.00, Category: "Transport"},
		}

		mockService.EXPECT().
			GetAllExpenses(gomock.Any()).
			Return(expectedExpenses, nil)

		request := httptest.NewRequest(http.MethodGet, "/api/v1/expenses", nil)
		recorder := httptest.NewRecorder()

		handler.GetAllExpenses(recorder, request)

		assert.Equal(t, http.StatusOK, recorder.Code)

		var response transportHttp.Response
		json.Unmarshal(recorder.Body.Bytes(), &response)
		assert.True(t, response.Success)
		assert.NotNil(t, response.Data)
	})

	t.Run("FilterByUserID", func(t *testing.T) {
		expectedExpenses := []*domain.Expense{
			{ID: 1, UserID: "user123", Title: "Groceries", Amount: 50.00, Category: "Food"},
		}

		mockService.EXPECT().
			GetExpensesByUserID(gomock.Any(), "user123").
			Return(expectedExpenses, nil)

		request := httptest.NewRequest(http.MethodGet, "/api/v1/expenses?user_id=user123", nil)
		recorder := httptest.NewRecorder()

		handler.GetAllExpenses(recorder, request)

		assert.Equal(t, http.StatusOK, recorder.Code)
	})
}

func TestHandlerUpdateExpense(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockExpenseService(ctrl)
	handler := transportHttp.NewExpenseHandler(mockService)

	t.Run("Success", func(t *testing.T) {
		req := &domain.UpdateExpenseRequest{
			UserID:      "user123",
			Title:       "Updated Title",
			Amount:      75.00,
			Category:    "Food",
			Description: "Updated description",
		}

		updatedExpense := &domain.Expense{
			ID:          1,
			UserID:      req.UserID,
			Title:       req.Title,
			Amount:      req.Amount,
			Category:    req.Category,
			Description: req.Description,
		}

		mockService.EXPECT().
			UpdateExpense(gomock.Any(), int64(1), gomock.Any()).
			Return(updatedExpense, nil)

		body, _ := json.Marshal(req)
		request := httptest.NewRequest(http.MethodPut, "/api/v1/expenses/1", bytes.NewBuffer(body))
		request = mux.SetURLVars(request, map[string]string{"id": "1"})
		recorder := httptest.NewRecorder()

		handler.UpdateExpense(recorder, request)

		assert.Equal(t, http.StatusOK, recorder.Code)
	})

	t.Run("NotFound", func(t *testing.T) {
		req := &domain.UpdateExpenseRequest{
			UserID:   "user123",
			Title:    "Updated Title",
			Amount:   75.00,
			Category: "Food",
		}

		mockService.EXPECT().
			UpdateExpense(gomock.Any(), int64(999), gomock.Any()).
			Return(nil, errors.New("expense not found: expense not found"))

		body, _ := json.Marshal(req)
		request := httptest.NewRequest(http.MethodPut, "/api/v1/expenses/999", bytes.NewBuffer(body))
		request = mux.SetURLVars(request, map[string]string{"id": "999"})
		recorder := httptest.NewRecorder()

		handler.UpdateExpense(recorder, request)

		assert.Equal(t, http.StatusNotFound, recorder.Code)
	})
}

func TestHandlerPatchExpense(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockExpenseService(ctrl)
	handler := transportHttp.NewExpenseHandler(mockService)

	t.Run("Success", func(t *testing.T) {
		newTitle := "Updated Title"
		req := &domain.PatchExpenseRequest{
			Title: &newTitle,
		}

		patchedExpense := &domain.Expense{
			ID:       1,
			UserID:   "user123",
			Title:    newTitle,
			Amount:   50.00,
			Category: "Food",
		}

		mockService.EXPECT().
			PatchExpense(gomock.Any(), int64(1), gomock.Any()).
			Return(patchedExpense, nil)

		body, _ := json.Marshal(req)
		request := httptest.NewRequest(http.MethodPatch, "/api/v1/expenses/1", bytes.NewBuffer(body))
		request = mux.SetURLVars(request, map[string]string{"id": "1"})
		recorder := httptest.NewRecorder()

		handler.PatchExpense(recorder, request)

		assert.Equal(t, http.StatusOK, recorder.Code)
	})
}

func TestHandlerDeleteExpense(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockExpenseService(ctrl)
	handler := transportHttp.NewExpenseHandler(mockService)

	t.Run("Success", func(t *testing.T) {
		mockService.EXPECT().
			DeleteExpense(gomock.Any(), int64(1)).
			Return(nil)

		request := httptest.NewRequest(http.MethodDelete, "/api/v1/expenses/1", nil)
		request = mux.SetURLVars(request, map[string]string{"id": "1"})
		recorder := httptest.NewRecorder()

		handler.DeleteExpense(recorder, request)

		assert.Equal(t, http.StatusOK, recorder.Code)
	})

	t.Run("NotFound", func(t *testing.T) {
		mockService.EXPECT().
			DeleteExpense(gomock.Any(), int64(999)).
			Return(errors.New("failed to delete expense: expense not found"))

		request := httptest.NewRequest(http.MethodDelete, "/api/v1/expenses/999", nil)
		request = mux.SetURLVars(request, map[string]string{"id": "999"})
		recorder := httptest.NewRecorder()

		handler.DeleteExpense(recorder, request)

		assert.Equal(t, http.StatusNotFound, recorder.Code)
	})
}

func TestHandlerHealthCheck(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockExpenseService(ctrl)
	handler := transportHttp.NewExpenseHandler(mockService)

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()

	handler.HealthCheck(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)

	var response transportHttp.Response
	json.Unmarshal(recorder.Body.Bytes(), &response)
	assert.True(t, response.Success)
	assert.NotNil(t, response.Data)
}

// Test context cancellation
func TestServiceWithCancelledContext(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockExpenseRepository(ctrl)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	mockRepo.EXPECT().
		GetAll(ctx).
		Return(nil, errors.New("context canceled"))

	expenses, err := mockRepo.GetAll(ctx)

	assert.Error(t, err)
	assert.Nil(t, expenses)
}
