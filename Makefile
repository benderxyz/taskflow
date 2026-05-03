.PHONY: run build test clean docker-up docker-down

run:
	go run cmd/api/main.go

build:
	go build -o bin/taskflow cmd/api/main.go

test:
	go test -v ./...

clean:
	rm -rf bin/

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

migrate:
	psql $(DB_URL) -f migrations/001_init.sql
