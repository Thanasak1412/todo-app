# Todo App - Go Clean Architecture

A sample REST API demonstrating Clean Architecture principles in Go with file-based data storage.

## Project Structure

```
todo-app/
├── cmd/
│   └── api/
│       └── main.go           # Application entry point
├── internal/
│   ├── domain/
│   │   └── todo.go           # Entity definitions & interfaces
│   ├── usecase/
│   │   └── todo_usecase.go   # Business logic
│   ├── repository/
│   │   └── todo_repository.go # Data access (file-based)
│   └── delivery/
│       └── http/
│           ├── handler.go    # HTTP handlers
│           └── router.go     # Route definitions
├── data/
│   └── todos.json            # Mock database file
├── go.mod
└── README.md
```

## Clean Architecture Layers

1. **Domain Layer** (`internal/domain`) - Contains entities and interface definitions
2. **Use Case Layer** (`internal/usecase`) - Contains business logic
3. **Repository Layer** (`internal/repository`) - Data access abstraction
4. **Delivery Layer** (`internal/delivery/http`) - HTTP handlers and routing

## Getting Started

### Prerequisites

- Go 1.21 or higher

### Installation

```bash
cd todo-app
go mod tidy
```

### Running the Server

```bash
go run cmd/api/main.go
```

Server will start at `http://localhost:8080`

## API Endpoints

| Method | Endpoint      | Description        |
|--------|---------------|--------------------|
| GET    | /health       | Health check       |
| GET    | /todos        | List all todos     |
| GET    | /todos/:id    | Get todo by ID     |
| POST   | /todos        | Create new todo    |
| PUT    | /todos/:id    | Update todo        |
| DELETE | /todos/:id    | Delete todo        |

## Example Requests

### Create Todo
```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title": "New Task", "description": "Task description"}'
```

### Get All Todos
```bash
curl http://localhost:8080/todos
```

### Update Todo
```bash
curl -X PUT http://localhost:8080/todos/{id} \
  -H "Content-Type: application/json" \
  -d '{"title": "Updated Task", "description": "Updated description", "completed": true}'
```

### Delete Todo
```bash
curl -X DELETE http://localhost:8080/todos/{id}
```
