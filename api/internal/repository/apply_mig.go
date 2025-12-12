package repository

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

func (db *ToDoRepo) ApplyMig(ctx context.Context) error {
	migDir := "sql"
	var files []string

	err := filepath.WalkDir(migDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && filepath.Ext(path) == ".sql" {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return err
	}

	sort.Strings(files)

	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}

		if _, err = db.pool.Exec(ctx, string(b)); err != nil {
			return err
		}
	}

	return nil
}
