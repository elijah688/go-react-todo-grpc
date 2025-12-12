package repository

import (
	"context"

	"github.com/google/uuid"
)

func (r *ToDoRepo) DeleteTodoByID(ctx context.Context, id uuid.UUID) error {
	if _, err := r.pool.Exec(ctx, "DELETE FROM todo WHERE id=$1", id); err != nil {
		return err
	}
	return nil
}
