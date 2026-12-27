# Go + PostgreSQL CRUD REST API

A small REST API using Go, `net/http`, `github.com/gorilla/mux`, `database/sql`, and PostgreSQL.

## Requirements

- Docker and Docker Compose (recommended), or Go 1.24+ and PostgreSQL.
- The sample uses `github.com/lib/pq` as the PostgreSQL driver.

## Run with Docker Compose

```bash
docker compose up --build
```

The API is available at `http://localhost:8080`; PostgreSQL is exposed on port `5432`.

Stop containers:

```bash
docker compose down
```

Remove containers and persisted database data:

```bash
docker compose down -v
```

`init.sql` is executed only when PostgreSQL initializes a new, empty data volume.

## Run locally

Start PostgreSQL and create the database/table using `init.sql`, then:

```bash
go mod tidy
DB_HOST=localhost DB_PORT=5432 DB_USER=postgres DB_PASSWORD=postgres DB_NAME=sample_db DB_SSLMODE=disable go run .
```

On Windows PowerShell, set the environment variables with `$env:DB_HOST = "localhost"` etc. before `go run .`.

## API

| Method | Endpoint | Description |
|---|---|---|
| GET | `/users` | Get all users |
| GET | `/users/{id}` | Get a user |
| POST | `/users` | Create a user |
| PUT | `/users/{id}` | Update a user |
| DELETE | `/users/{id}` | Delete a user |

### Create a user

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"username":"david","email":"david@example.com","phone":"0123456789","dateOfBirth":"1992-08-20T00:00:00Z"}'
```

### Other examples

```bash
curl http://localhost:8080/users
curl http://localhost:8080/users/1
curl -X PUT http://localhost:8080/users/1 -H "Content-Type: application/json" -d '{"username":"john-updated","email":"john@example.com","phone":"0999999999","dateOfBirth":"1990-01-01T00:00:00Z"}'
curl -X DELETE http://localhost:8080/users/1
```

The `dateOfBirth` field is represented as an RFC 3339 timestamp in JSON and stored as a PostgreSQL `DATE`.

## Project structure

```text
go-postgres-crud/
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── main.go
├── db.go
├── user.go
└── init.sql
```

## Notes
- Can run with debug mode
- Cannot run by "go run main.go"