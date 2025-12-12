package repository

import (
	"api/internal/repository/model"
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	GetTodos(ctx context.Context, limit, offset int) ([]model.Todo, error)
	ApplyMig(ctx context.Context) error
	UpsertTodo(ctx context.Context, t model.Todo) (*model.Todo, error)
	DeleteTodoByID(ctx context.Context, id uuid.UUID) error
}
