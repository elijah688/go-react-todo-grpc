package service

import (
	"api/internal/repository"
)

type TodoService struct {
	repo repository.Repository
}

func New(repo repository.Repository) *TodoService {
	return &TodoService{repo}
}
