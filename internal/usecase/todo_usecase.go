package usecase

import (
	"time"

	"github.com/google/uuid"

	"todo-app/internal/domain"
)

// TodoUseCaseImpl implements the TodoUseCase interface
type TodoUseCaseImpl struct {
	repo domain.TodoRepository
}

// NewTodoUseCase creates a new todo use case
func NewTodoUseCase(repo domain.TodoRepository) *TodoUseCaseImpl {
	return &TodoUseCaseImpl{
		repo: repo,
	}
}

// GetAll returns all todos
func (uc *TodoUseCaseImpl) GetAll() ([]domain.Todo, error) {
	return uc.repo.GetAll()
}

// GetByID returns a todo by ID
func (uc *TodoUseCaseImpl) GetByID(id string) (*domain.Todo, error) {
	return uc.repo.GetByID(id)
}

// Create creates a new todo with business logic
func (uc *TodoUseCaseImpl) Create(title, description string) (*domain.Todo, error) {
	now := time.Now()
	todo := &domain.Todo{
		Title:       title,
		ID:          uuid.New().String(),
		Description: description,
		Completed:   false,
		CreatedAt:   now,
		UpdatedAt:   now,
		Deleted:     false,
	}

	if err := uc.repo.Create(todo); err != nil {
		return nil, err
	}

	return todo, nil
}

// Update updates an existing todo
func (uc *TodoUseCaseImpl) Update(id, title, description string, completed bool) (*domain.Todo, error) {
	todo, err := uc.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	todo.Title = title
	todo.Description = description
	todo.Completed = completed
	todo.UpdatedAt = time.Now()

	if err := uc.repo.Update(todo); err != nil {
		return nil, err
	}

	return todo, nil
}

// Delete removes a todo
func (uc *TodoUseCaseImpl) Delete(id string) error {
	return uc.repo.Delete(id)
}
