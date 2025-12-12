package repository

import (
	"api/internal/repository/model"
	"context"
)

func (db *ToDoRepo) GetTodos(ctx context.Context, limit, offset int) ([]model.Todo, error) {
	if offset < 1 {
		offset = 0
	}
	if limit < 1 {
		limit = 10
	}

	rows, err := db.pool.Query(
		ctx,
		`SELECT id, title, content, created_at, updated_at
		 FROM todo
		 ORDER BY updated_at DESC, id DESC
		 LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []model.Todo
	for rows.Next() {
		var t model.Todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Content, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}

	return todos, rows.Err()
}
