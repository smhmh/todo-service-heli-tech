package app

import (
	"context"
	"time"
	"todo-service/domain"
	"todo-service/ports"

	"github.com/google/uuid"
)

type Service struct {
	repo ports.TodoRepository
	now  func() time.Time
}

func NewService(repo ports.TodoRepository, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{repo: repo, now: now}
}

func (s *Service) CreateTodo(ctx context.Context, cmd ports.CreateTodoCmd) (*domain.Todo, error) {
	t := &domain.Todo{
		ID:          uuid.New(),
		Description: cmd.Description,
		DueDate:     cmd.DueDate,
	}
	if err := t.Validate(); err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}
