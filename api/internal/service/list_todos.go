package service

import (
	todov1 "api/internal/gen/v1"
	"context"
)

func (s *TodoService) ListTodos(
	ctx context.Context,
	req *todov1.ListTodosRequest,
) (*todov1.ListTodosResponse, error) {

	repoRes, err := s.repo.GetTodos(ctx, int(req.GetLimit()), int(req.GetOffset()))
	if err != nil {
		return nil, err
	}

	todos := make([]*todov1.Todo, 0)
	for _, r := range repoRes {
		todos = append(todos, &todov1.Todo{
			Id:        r.ID.String(),
			Title:     r.Title,
			Content:   r.Content,
			CreatedAt: r.CreatedAt.String(),
			UpdatedAt: r.UpdatedAt.String(),
		})
	}
	return &todov1.ListTodosResponse{
		Todos: todos,
	}, nil
}
