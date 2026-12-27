DB      ?= test_pg
ADDR    ?= :8080

.PHONY: db-create migrate reset run build tidy

db-create:
	createdb $(DB) 2>/dev/null || echo "database $(DB) already exists"

migrate:
	psql -v ON_ERROR_STOP=1 -d $(DB) -f migrations/0001_init.sql

reset: db-create
	psql -v ON_ERROR_STOP=1 -d $(DB) -c 'DROP TABLE IF EXISTS users;'
	$(MAKE) migrate

run:
	HTTP_ADDR=$(ADDR) go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

tidy:
	go mod tidy