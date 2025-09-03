## TODOService

### Overview

A minimal Todo service built with Hexagonal Architecture (Ports & Adapters) in Go. It uses Ent as the ORM and PostgreSQL for persistence. HTTP inbound is implemented with Gin.

### Architecture

- Domain: core business model (`src/domain`)
- Application: use-cases/service layer (`src/app`)
- Ports: input/output interfaces and DTOs (`src/ports`)
- Adapters:
  - HTTP (Gin) inbound: `src/adapters/httpserver`
  - PostgreSQL (Ent) outbound: `src/adapters/postgres`
- Infrastructure: Ent client and schema in `src/ent`

### Prerequisites

- Docker and Docker Compose
- Make

### Configuration

Create a `.env` file at project root (already git-ignored):

```
POSTGRES_USER=api_user
POSTGRES_PASSWORD=password
POSTGRES_DB=api
POSTGRES_PORT=5432
```

### Running the App

```
make run
```

This will:
- Build the app image
- Start `postgres` and `app` services
- Expose the API on port 8080

### API

- POST /todos

Request:

```
curl -X POST http://localhost:8080/todos \
  -H 'Content-Type: application/json' \
  -d '{"description":"Buy milk","due_date":"2030-01-01T10:00:00Z"}'
```

Response (201):

```
{
  "id": "<uuid>",
  "description": "Buy milk",
  "due_date": "2030-01-01T10:00:00Z"
}
```

### Testing

Unit tests (Dockerized):

```
make test
```

Notes:
- The unit tests include an in-memory fake implementation of the repository to avoid DB dependency.
- There is also an optional Postgres integration test (skipped unless `TEST_DATABASE_URL` is set). To run it, add `TEST_DATABASE_URL` to `.env` file as following and run test.

```
TEST_DATABASE_URL='postgres://api_user:password@localhost:5432/api?sslmode=disable'
```

### Housekeeping

```
make cleanup
```

Stops and removes running containers created by docker compose.



### Ent development

To add a new entity with Ent:

1) Generate a new schema with the Ent CLI (recommended):

```
cd src
go run -mod=mod entgo.io/ent/cmd/ent new User
```

Then edit the generated `src/ent/schema/user.go` to define fields and edges. For example:

```
package schema

import (
    "entgo.io/ent"
    "entgo.io/ent/schema/field"
)

type User struct { ent.Schema }

func (User) Fields() []ent.Field {
    return []ent.Field{
        field.String("name"),
        field.String("email").Unique(),
    }
}

func (User) Edges() []ent.Edge { return nil }
```

2) Generate code (from `src` directory):

```
cd src
go generate ./ent
```

This runs the directive in `src/ent/generate.go` and produces code under `src/ent/...`.

3) Apply migrations at runtime (already handled in `main.go`):

```
if err := client.Schema.Create(context.Background()); err != nil { /* ... */ }
```

4) Use the generated client in adapters/repositories as needed.

