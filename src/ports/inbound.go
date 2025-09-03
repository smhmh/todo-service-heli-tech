package ports

import (
	"context"
	"time"
	"todo-service/domain"
)

type CreateTodoCmd struct {
	Description string
	DueDate     time.Time
}

type TodoApp interface {
	CreateTodo(ctx context.Context, cmd CreateTodoCmd) (*domain.Todo, error)
}
