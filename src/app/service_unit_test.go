package app_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"todo-service/app"
	"todo-service/domain"
	"todo-service/ports"
)

// fakeRepo is an in-memory implementation of ports.TodoRepository.
type fakeRepo struct {
	mu   sync.Mutex
	data map[uuid.UUID]*domain.Todo
}

func newFakeRepo() *fakeRepo { return &fakeRepo{data: make(map[uuid.UUID]*domain.Todo)} }

func (f *fakeRepo) Create(ctx context.Context, t *domain.Todo) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.data[t.ID] = &domain.Todo{ID: t.ID, Description: t.Description, DueDate: t.DueDate}
	return nil
}

func TestCreateTodo_StoresInMemoryRepo(t *testing.T) {
	repo := newFakeRepo()
	svc := app.NewService(repo, time.Now)

	cmd := ports.CreateTodoCmd{Description: "unit-inmem", DueDate: time.Now().Add(time.Hour)}
	ctx := context.Background()
	created, err := svc.CreateTodo(ctx, cmd)
	if err != nil {
		t.Fatalf("CreateTodo returned error: %v", err)
	}

	repo.mu.Lock()
	defer repo.mu.Unlock()
	stored, ok := repo.data[created.ID]
	if !ok {
		t.Fatalf("todo not stored in fake repo")
	}
	if stored.Description != cmd.Description {
		t.Fatalf("description mismatch: got %q want %q", stored.Description, cmd.Description)
	}
}

func TestCreateTodo_Validation(t *testing.T) {
	repo := newFakeRepo()
	svc := app.NewService(repo, time.Now)

	_, err := svc.CreateTodo(context.Background(), ports.CreateTodoCmd{Description: "", DueDate: time.Now().Add(time.Hour)})
	if err == nil {
		t.Fatalf("expected error for empty description")
	}
	_, err = svc.CreateTodo(context.Background(), ports.CreateTodoCmd{Description: "x", DueDate: time.Time{}})
	if err == nil {
		t.Fatalf("expected error for zero due date")
	}
	_, err = svc.CreateTodo(context.Background(), ports.CreateTodoCmd{Description: "x", DueDate: time.Now().Add(-time.Hour)})
	if err == nil {
		t.Fatalf("expected error for past due date")
	}
}
