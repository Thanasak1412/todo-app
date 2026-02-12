package repository

import (
	"encoding/json"
	"errors"
	"os"
	"sync"

	"todo-app/internal/domain"
)

var (
	ErrNotFound = errors.New("todo not found")
)

// FileRepository implements TodoRepository using JSON file storage
type FileRepository struct {
	filePath string
	mu       sync.RWMutex
}

// NewFileRepository creates a new file-based repository
func NewFileRepository(filePath string) *FileRepository {
	return &FileRepository{
		filePath: filePath,
	}
}

func (r *FileRepository) readFile() ([]domain.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []domain.Todo{}, nil
		}
		return nil, err
	}

	var todos []domain.Todo
	if err := json.Unmarshal(data, &todos); err != nil {
		return nil, err
	}

	return todos, nil
}

func (r *FileRepository) writeFile(todos []domain.Todo) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(r.filePath, data, 0644)
}

// GetAll returns all todos
func (r *FileRepository) GetAll() ([]domain.Todo, error) {
	all, err := r.readFile()
	if err != nil {
		return nil, err
	}

	filtered := make([]domain.Todo, 0, len(all))
	for _, todo := range all {
		if !todo.Deleted {
			filtered = append(filtered, todo)
		}
	}

	return filtered, nil
}

// GetByID returns a todo by its ID
func (r *FileRepository) GetByID(id string) (*domain.Todo, error) {
	todos, err := r.readFile()
	if err != nil {
		return nil, err
	}

	for _, todo := range todos {
		if todo.ID == id && !todo.Deleted {
			return &todo, nil
		}
	}

	return nil, ErrNotFound
}

// Create adds a new todo
func (r *FileRepository) Create(todo *domain.Todo) error {
	todos, err := r.readFile()
	if err != nil {
		return err
	}

	if !todo.Deleted {
		todo.Deleted = false
	}

	todos = append(todos, *todo)
	return r.writeFile(todos)
}

// Update modifies an existing todo
func (r *FileRepository) Update(todo *domain.Todo) error {
	todos, err := r.readFile()
	if err != nil {
		return err
	}

	for i, t := range todos {
		if t.ID == todo.ID && !t.Deleted {
			todos[i] = *todo
			return r.writeFile(todos)
		}
	}

	return ErrNotFound
}

// Delete removes a todo by ID
func (r *FileRepository) Delete(id string) error {
	todos, err := r.readFile()
	if err != nil {
		return err
	}

	for i, todo := range todos {
		if todo.ID == id && !todo.Deleted {
			todos[i].Deleted = true
			return r.writeFile(todos)
		}
	}

	return ErrNotFound
}
