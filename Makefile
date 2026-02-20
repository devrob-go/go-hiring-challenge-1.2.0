tidy ::
	@go mod tidy && go mod vendor

seed ::
	@go run cmd/main.go seed

migrate-up ::
	@go run cmd/main.go migrate up

migrate-down ::
	@go run cmd/main.go migrate down

migrate-fresh ::
	@go run cmd/main.go migrate clean
	@go run cmd/main.go migrate up

run ::
	@go run cmd/main.go server

test ::
	@go test -v -count=1 -race ./... -coverprofile=coverage.out -covermode=atomic

docker-up ::
	docker compose up -d postgres app

docker-build ::
	docker compose up -d --build
	docker compose exec -T app /app/challenge seed

docker-down ::
	docker compose down

fmt ::
	@go fmt ./...
