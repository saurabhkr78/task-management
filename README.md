# Task Management API

A RESTful task management API built with Go, Fiber, and PostgreSQL.

## Features

- User Authentication (JWT)
- Create, Read, Update, Delete Tasks
- Protected Routes using Middleware
- PostgreSQL Database with GORM ORM
- Simple Frontend UI

## Prerequisites

- Go 1.18+
- PostgreSQL
- Docker (Optional, for running Postgres)

## Setup

1.  Clone the repository.
2.  Install dependencies:
    ```bash
    go mod download
    ```
3.  Set up the database. You can use Docker:
    ```bash
    docker run --name task-postgres -e POSTGRES_PASSWORD=password -e POSTGRES_DB=task_management -p 5432:5432 -d postgres
    ```
4.  Create a `.env` file based on `.env.example`:
    ```bash
    cp .env.example .env
    ```
    Update the values if necessary.

## Running the Application

```bash
go run cmd/main.go
```

The server will start on `http://localhost:3000`.

## API Endpoints

- `POST /api/auth/register`: Register a new user
- `POST /api/auth/login`: Login
- `GET /api/tasks`: Get all tasks (Protected)
- `POST /api/tasks`: Create a task (Protected)
- `PUT /api/tasks/:id`: Update a task (Protected)
- `DELETE /api/tasks/:id`: Delete a task (Protected)

## Frontend

Access `http://localhost:3000` in your browser to use the simple UI.
