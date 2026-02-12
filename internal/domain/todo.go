package domain

import "time"

// Todo represents the core entity
type Todo struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Completed   bool      `json:"completed"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Deleted     bool      `json:"deleted"`
}

// TodoRepository defines the interface for todo data operations
type TodoRepository interface {
	GetAll() ([]Todo, error)
	GetByID(id string) (*Todo, error)
	Create(todo *Todo) error
	Update(todo *Todo) error
	Delete(id string) error
}

// TodoUseCase defines the interface for todo business logic
type TodoUseCase interface {
	GetAll() ([]Todo, error)
	GetByID(id string) (*Todo, error)
	Create(title, description string) (*Todo, error)
	Update(id, title, description string, completed bool) (*Todo, error)
	Delete(id string) error
}
