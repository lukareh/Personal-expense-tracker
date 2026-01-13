# Setup and Run Flow

1. Create Database and Tables
# admin = PostgreSQL default superuser username
# pass123 = password from .env file
PGPASSWORD=pass123 psql -U admin -f migrations/expenses.sql

2. Insert Seed Data
PGPASSWORD=pass123 psql -U admin -d expense_tracker -f seed_data.sql

3. Run Backend Server
go run cmd/main.go

Or with Make:
make run

4. Import Postman Collection
-  Open Postman
-  Click Import button
-  Select `postman_collection.json` file
-  Collection is ready to use

5. Test with Postman
- Base URL is already set: `http://localhost:8080`
- Run any request from the collection
- Variables auto-update after creating expenses

6. Run Tests with Mocks
go test ./tests -v

With coverage:
go test ./tests -cover

Generate coverage report:
go test ./tests -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html

Or with Make:
make test
make test-cover

7. Regenerate Mocks (if interfaces change)
mockgen -source=internal/domain/interfaces.go -destination=tests/mocks/mock_interfaces.go -package=mocks

Or with Make:
make mocks

Quick Verify
# Check server health
curl http://localhost:8080/health

# Get all expenses
curl http://localhost:8080/api/v1/expenses

# Create expense
curl -X POST http://localhost:8080/api/v1/expenses \
  -H "Content-Type: application/json" \
  -d '{"user_id":"user123","title":"Test","amount":50,"category":"Food","date":"2026-01-13"}'


API Endpoints:
- `POST /api/v1/expenses` - Create a new expense
- `GET /api/v1/expenses` - Get all expenses
- `GET /api/v1/expenses/{id}` - Get expense by ID
- `PUT /api/v1/expenses/{id}` - Update expense (full update)
- `PATCH /api/v1/expenses/{id}` - Partially update expense
- `DELETE /api/v1/expenses/{id}` - Delete expense