package repository

import (
	"api/internal/repository/model"
	"context"
)

func (db *ToDoRepo) UpsertTodo(ctx context.Context, t model.Todo) (*model.Todo, error) {

	row := db.pool.QueryRow(
		ctx,
		`INSERT INTO todo (id, title, content, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (id)
		 DO UPDATE SET
		   title = EXCLUDED.title,
		   content = EXCLUDED.content,
		   updated_at = EXCLUDED.updated_at
		 RETURNING id, title, content, created_at, updated_at`,
		t.ID, t.Title, t.Content, t.CreatedAt, t.UpdatedAt,
	)

	var res model.Todo
	if err := row.Scan(&res.ID, &res.Title, &res.Content, &res.CreatedAt, &res.UpdatedAt); err != nil {
		return nil, err
	}

	return &res, nil
}
