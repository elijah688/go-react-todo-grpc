package service

import (
	todov1 "api/internal/gen/v1"
	"api/internal/repository/model"
	"context"
	"time"

	"github.com/google/uuid"
)

func (s *TodoService) UpsertTodo(ctx context.Context, req *todov1.UpsertTodoRequest) (*todov1.UpsertTodoResponse, error) {

	id := uuid.New()
	if reqID := req.GetId(); reqID != "" {
		id = uuid.MustParse(reqID)
	}

	now := time.Now()

	createdAt := now
	if reqCreatedAt := req.GetCreatedAt(); reqCreatedAt != "" {
		const layout = "2006-01-02 15:04:05.999999 -0700 MST"

		createdAtParsed, err := time.Parse(layout, layout)
		if err != nil {
			return nil, err
		}
		createdAt = createdAtParsed
	}

	repoRes, err := s.repo.UpsertTodo(ctx, model.Todo{
		ID:        id,
		Title:     req.GetTitle(),
		Content:   req.GetContent(),
		UpdatedAt: time.Now(),
		CreatedAt: createdAt,
	})

	if err != nil {
		return nil, err
	}

	return &todov1.UpsertTodoResponse{
		Todo: &todov1.Todo{
			Id:        repoRes.ID.String(),
			Title:     repoRes.Title,
			Content:   repoRes.Content,
			CreatedAt: repoRes.CreatedAt.String(),
			UpdatedAt: repoRes.UpdatedAt.String(),
		},
	}, nil

}
