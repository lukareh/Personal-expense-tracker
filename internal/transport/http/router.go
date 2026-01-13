package http

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

// SetupRouter creates and configures the HTTP router
func SetupRouter(handler *ExpenseHandler) *mux.Router {
	router := mux.NewRouter()

	// Middleware
	router.Use(loggingMiddleware)
	router.Use(corsMiddleware)

	// API routes
	api := router.PathPrefix("/api/v1").Subrouter()

	// Expense routes
	api.HandleFunc("/expenses", handler.CreateExpense).Methods(http.MethodPost, http.MethodOptions)
	api.HandleFunc("/expenses", handler.GetAllExpenses).Methods(http.MethodGet, http.MethodOptions)
	api.HandleFunc("/expenses/{id}", handler.GetExpenseByID).Methods(http.MethodGet, http.MethodOptions)
	api.HandleFunc("/expenses/{id}", handler.UpdateExpense).Methods(http.MethodPut, http.MethodOptions)
	api.HandleFunc("/expenses/{id}", handler.PatchExpense).Methods(http.MethodPatch, http.MethodOptions)
	api.HandleFunc("/expenses/{id}", handler.DeleteExpense).Methods(http.MethodDelete, http.MethodOptions)

	// Health check route
	router.HandleFunc("/health", handler.HealthCheck).Methods(http.MethodGet)

	return router
}

// loggingMiddleware logs incoming requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.RemoteAddr, r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

// corsMiddleware adds CORS headers
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
