package http

import (
	"encoding/json"
	"expense-tracker/internal/domain"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// ExpenseHandler handles HTTP requests for expenses
type ExpenseHandler struct {
	service domain.ExpenseService
}

// NewExpenseHandler creates a new expense handler
func NewExpenseHandler(service domain.ExpenseService) *ExpenseHandler {
	return &ExpenseHandler{
		service: service,
	}
}

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// CreateExpense handles POST /api/v1/expenses
func (h *ExpenseHandler) CreateExpense(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateExpenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	expense, err := h.service.CreateExpense(r.Context(), &req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == domain.ErrInvalidTitle || err == domain.ErrInvalidAmount ||
			err == domain.ErrInvalidCategory || err == domain.ErrInvalidUserID ||
			err == domain.ErrInvalidDate {
			statusCode = http.StatusBadRequest
		}
		respondWithError(w, statusCode, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, expense)
}

// GetAllExpenses handles GET /api/v1/expenses
func (h *ExpenseHandler) GetAllExpenses(w http.ResponseWriter, r *http.Request) {
	// Check if user_id query parameter is provided
	userID := r.URL.Query().Get("user_id")

	var expenses []*domain.Expense
	var err error

	if userID != "" {
		expenses, err = h.service.GetExpensesByUserID(r.Context(), userID)
	} else {
		expenses, err = h.service.GetAllExpenses(r.Context())
	}

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, expenses)
}

// GetExpenseByID handles GET /api/v1/expenses/{id}
func (h *ExpenseHandler) GetExpenseByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid expense ID")
		return
	}

	expense, err := h.service.GetExpenseByID(r.Context(), id)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if fmt.Sprint(err) == "failed to get expense: expense not found" {
			statusCode = http.StatusNotFound
		}
		respondWithError(w, statusCode, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, expense)
}

// UpdateExpense handles PUT /api/v1/expenses/{id}
func (h *ExpenseHandler) UpdateExpense(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid expense ID")
		return
	}

	var req domain.UpdateExpenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	expense, err := h.service.UpdateExpense(r.Context(), id, &req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == domain.ErrInvalidTitle || err == domain.ErrInvalidAmount ||
			err == domain.ErrInvalidCategory || err == domain.ErrInvalidUserID ||
			err == domain.ErrInvalidDate {
			statusCode = http.StatusBadRequest
		} else if fmt.Sprint(err) == "expense not found: expense not found" {
			statusCode = http.StatusNotFound
		}
		respondWithError(w, statusCode, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, expense)
}

// PatchExpense handles PATCH /api/v1/expenses/{id}
func (h *ExpenseHandler) PatchExpense(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid expense ID")
		return
	}

	var req domain.PatchExpenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	expense, err := h.service.PatchExpense(r.Context(), id, &req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == domain.ErrInvalidAmount || err == domain.ErrInvalidDate {
			statusCode = http.StatusBadRequest
		} else if fmt.Sprint(err) == "expense not found: expense not found" {
			statusCode = http.StatusNotFound
		}
		respondWithError(w, statusCode, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, expense)
}

// DeleteExpense handles DELETE /api/v1/expenses/{id}
func (h *ExpenseHandler) DeleteExpense(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid expense ID")
		return
	}

	err = h.service.DeleteExpense(r.Context(), id)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if fmt.Sprint(err) == "failed to delete expense: expense not found" {
			statusCode = http.StatusNotFound
		}
		respondWithError(w, statusCode, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Expense deleted successfully"})
}

// HealthCheck handles GET /health
func (h *ExpenseHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	respondWithJSON(w, http.StatusOK, map[string]string{
		"status":  "healthy",
		"service": "expense-tracker",
	})
}

// respondWithJSON sends a JSON response
func respondWithJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := Response{
		Success: true,
		Data:    data,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

// respondWithError sends an error response
func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := Response{
		Success: false,
		Error:   message,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding error response: %v", err)
	}
}
