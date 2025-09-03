package app_test

import (
	"context"
	stdsql "database/sql"
	"os"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/lib/pq"

	"todo-service/adapters/postgres"
	"todo-service/app"
	"todo-service/ent"
	"todo-service/ports"
)

// TestCreateTodo_PersistsInPostgres verifies creation and persistence using a real Postgres
func TestCreateTodo_PersistsInPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping Postgres integration test")
	}

	sqldb, err := stdsql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer sqldb.Close()

	drv := entsql.OpenDB(dialect.Postgres, sqldb)
	client := ent.NewClient(ent.Driver(drv))
	defer client.Close()

	// Ensure schema is present
	if err := client.Schema.Create(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	repo := postgres.NewEntRepo(client)
	svc := app.NewService(repo, time.Now)

	cmd := ports.CreateTodoCmd{
		Description: "integration-test",
		DueDate:     time.Now().Add(24 * time.Hour),
	}

	ctx := context.Background()
	created, err := svc.CreateTodo(ctx, cmd)
	if err != nil {
		t.Fatalf("CreateTodo: %v", err)
	}

	// Verify persisted via Ent
	fetched, err := client.Todo.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("fetch created todo: %v", err)
	}

	if fetched.Description != cmd.Description {
		t.Fatalf("description mismatch: got %q want %q", fetched.Description, cmd.Description)
	}

	// Cleanup
	_ = client.Todo.DeleteOneID(created.ID).Exec(ctx)
}
