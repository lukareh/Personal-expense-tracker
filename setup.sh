#!/bin/bash

# Setup script for Personal Expense Tracker

set -e

echo "========================================="
echo "Personal Expense Tracker - Setup Script"
echo "========================================="
echo ""

# Check if PostgreSQL is installed
if ! command -v psql &> /dev/null; then
    echo "❌ PostgreSQL is not installed. Please install PostgreSQL first."
    exit 1
fi

echo "✅ PostgreSQL is installed"

# Load environment variables
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
else
    echo "⚠️  .env file not found. Creating from .env.example..."
    cp .env.example .env
    export $(cat .env | grep -v '^#' | xargs)
fi

echo "✅ Environment variables loaded"

# Create database if it doesn't exist
echo ""
echo "Creating database '$DB_NAME'..."
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -U $DB_USER -tc "SELECT 1 FROM pg_database WHERE datname = '$DB_NAME'" | grep -q 1 || \
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -U $DB_USER -c "CREATE DATABASE $DB_NAME"

echo "✅ Database '$DB_NAME' is ready"

# Run migrations
echo ""
echo "Running database migrations..."
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -U $DB_USER -d $DB_NAME -f migrations/001_create_expenses_table.sql

echo "✅ Database migrations completed"

# Install Go dependencies
echo ""
echo "Installing Go dependencies..."
go mod download
go mod tidy

echo "✅ Go dependencies installed"

# Install mockgen if not already installed
echo ""
echo "Installing mockgen for generating mocks..."
go install github.com/golang/mock/mockgen@v1.6.0

echo "✅ mockgen installed"

# Generate mocks
echo ""
echo "Generating mocks..."
mkdir -p tests/mocks
~/go/bin/mockgen -source=internal/domain/interfaces.go -destination=tests/mocks/mock_interfaces.go -package=mocks

echo "✅ Mocks generated"

# Run tests
echo ""
echo "Running tests..."
go test ./tests -v

echo ""
echo "========================================="
echo "✅ Setup completed successfully!"
echo "========================================="
echo ""
echo "To start the server, run:"
echo "  make run"
echo ""
echo "Or:"
echo "  go run cmd/main.go"
echo ""
echo "The server will be available at: http://localhost:8080"
echo ""
echo "Import postman_collection.json into Postman to test the API"
echo ""
