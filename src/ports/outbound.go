package ports

import (
	"context"
	"todo-service/domain"
)

type TodoRepository interface {
	Create(ctx context.Context, t *domain.Todo) error
}
