package service

import (
	todov1 "api/internal/gen/v1"
	"context"

	"github.com/google/uuid"
)

func (s *TodoService) DeleteTodo(
	ctx context.Context,
	req *todov1.DeleteTodoRequest,
) (*todov1.DeleteTodoResponse, error) {

	if err := s.repo.DeleteTodoByID(ctx, uuid.MustParse(req.GetId())); err != nil {
		return nil, err
	}
	return &todov1.DeleteTodoResponse{Success: true}, nil
}
