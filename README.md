# Personal Expense Tracker

A backend API service for managing personal expenses, built with Golang and PostgreSQL.

## About the Project

This is a Personal Expense Tracker backend project developed using Golang. It helps user to add, view, update and delete their daily expenses using REST APIs. Project also includes database migration, seed data, testing and Postman collection for API testing.

### Database Used

The database used in this project is PostgreSQL.

### Assignment Submission

As asked in the assignment "Personal Expense Tracker", I have uploaded the complete backend project on GitHub and submitted the GIT repository link on Openverse.

The repository contains source code, database setup, API endpoints, test cases and instructions in FLOW.md file to run the project locally.

Along with this, a sample form based frontend is also being developed by me to test the APIs, apart from using Postman.

## Getting Started

Clone the repository and follow the installation steps below to set up the project locally.

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 14 or higher
- Make (optional, for using Makefile commands)

## Installation

1. Clone the repository
2. Set up PostgreSQL database
3. Run database migrations: `make migrate`
4. Load seed data: `make seed`
5. Build the project: `make build`
6. Run the application: `make run`

## Available Scripts

- `make build` - Build the application binary
- `make run` - Run the application
- `make test` - Run all tests
- `make migrate` - Run database migrations
- `make seed` - Load seed data into database

## Additional Commands

- `make clean` - Remove built binaries
- View [FLOW.md](FLOW.md) for detailed setup and usage instructions
- Import [postman_collection.json](postman_collection.json) for API testing