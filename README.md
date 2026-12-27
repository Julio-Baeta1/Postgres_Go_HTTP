Minimal Go + PostgreSQL HTTP API (stdlib mux, pgx v5).

## Setup

    make db-create
    make migrate
    make run

## Endpoints

| Method | Path              | Description        |
|--------|-------------------|--------------------|
| GET    | /healthz          | Liveness + DB ping |
| GET    | /api/users        | List users         |
| POST   | /api/users        | Create user        |
| GET    | /api/users/{id}   | Fetch one user     |
| PUT    | /api/users/{id}   | Replace one user   |
| DELETE | /api/users/{id}   | Delete one user    |

## Try it

    curl -s localhost:8080/healthz
    curl -s -X POST localhost:8080/api/users \
      -H 'Content-Type: application/json' \
      -d '{"email":"a@b.com","name":"Ada"}'
    curl -s localhost:8080/api/users


## compile and vet
go build ./... && go vet ./...
Both must print nothing. A compile error here means a heredoc got mangled — most often the Makefile step, since the recipe lines need real tabs (the heredoc preserves them if you copy the block verbatim).

## run and smoke-test (two terminals)
Terminal A:
make run
Terminal B:
curl -s localhost:8080/healthz; echo
curl -s -X POST localhost:8080/api/users -H 'Content-Type: application/json' -d '{"email":"ada@example.com","name":"Ada"}'; echo
curl -s localhost:8080/api/users/1; echo
curl -s -X PUT localhost:8080/api/users/1 -H 'Content-Type: application/json' -d '{"email":"ada@example.com","name":"Ada Lovelace"}'; echo
curl -si -X DELETE localhost:8080/api/users/1 | head -1
curl -si localhost:8080/api/users/1 | head -1
Expected: 200 healthz, 201 create, 200 get/update, 204 delete, then 404.