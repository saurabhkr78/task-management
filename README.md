# Task Management API

A RESTful task management API built with Go, Fiber, and PostgreSQL.

## Features

- User Authentication (JWT)
- Create, Read, Update, Delete Tasks
- Protected Routes using Middleware
- PostgreSQL Database with GORM ORM
- Simple Frontend UI

## Database Models

### ER Model (Entity-Relationship)

The database consists of two main entities: **User** and **Task**.

-   **User**: Represents a registered user of the application.
-   **Task**: Represents a task created by a user.
-   **Relationship**: One-to-Many (1:N) between `User` and `Task`. A single user can have multiple tasks, but each task belongs to only one user.

### Relational Schema

#### 1. Users Table (`users`)

| Column       | Type        | Constraints                    | Description                                |
| :----------- | :---------- | :----------------------------- | :----------------------------------------- |
| `id`         | SERIAL      | PRIMARY KEY                    | Unique identifier for the user.            |
| `created_at` | TIMESTAMPTZ |                                | Timestamp when the user was created.       |
| `updated_at` | TIMESTAMPTZ |                                | Timestamp when the user was last updated.  |
| `deleted_at` | TIMESTAMPTZ | NULLABLE                       | Timestamp for soft deletes (GORM default). |
| `username`   | VARCHAR     | UNIQUE, NOT NULL               | The user's login username.                 |
| `password`   | VARCHAR     | NOT NULL                       | The user's hashed password (bcrypt).       |

#### 2. Tasks Table (`tasks`)

| Column        | Type        | Constraints                     | Description                                |
| :------------ | :---------- | :------------------------------ | :----------------------------------------- |
| `id`          | SERIAL      | PRIMARY KEY                     | Unique identifier for the task.            |
| `created_at`  | TIMESTAMPTZ |                                 | Timestamp when the task was created.       |
| `updated_at`  | TIMESTAMPTZ |                                 | Timestamp when the task was last updated.  |
| `deleted_at`  | TIMESTAMPTZ | NULLABLE                        | Timestamp for soft deletes.                |
| `title`       | VARCHAR     | NOT NULL                        | Title of the task.                         |
| `description` | TEXT        |                                 | Detailed description of the task.          |
| `status`      | VARCHAR     | DEFAULT 'pending'               | Current status of the task.                |
| `user_id`     | INTEGER     | FOREIGN KEY (refs `users`.`id`) | ID of the user who owns this task.         |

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
