package main

import (
	"context"
	stdsql "database/sql"
	"log"
	"os"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/lib/pq"

	"todo-service/adapters/httpserver"
	"todo-service/adapters/postgres"
	"todo-service/app"
	"todo-service/ent"
)

func main() {
	// Configuration via environment variables
	dsn := getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/todos?sslmode=disable")
	addr := getenv("HTTP_ADDR", ":8080")

	// Connect to Postgres using database/sql and wrap with Ent SQL driver
	sqlDB, err := stdsql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer sqlDB.Close()

	drv := entsql.OpenDB(dialect.Postgres, sqlDB)
	client := ent.NewClient(ent.Driver(drv))
	defer client.Close()

	// Run schema migrations
	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	// Build hexagon
	repo := postgres.NewEntRepo(client)
	application := app.NewService(repo, time.Now)
	httpAdapter := httpserver.New(application)

	router := httpAdapter.Router()

	//start listening
	if err := router.Run(addr); err != nil {
		log.Fatalf("http server: %v", err)
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
