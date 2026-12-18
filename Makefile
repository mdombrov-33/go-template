.PHONY: run build fmt test test-integration check migrate-up migrate-down migrate-status db-up db-down

run:
	@./scripts/with-env.sh go run ./cmd/api
build:
	go build -trimpath -o bin/api ./cmd/api
fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')
test:
	go test -race ./...
test-integration:
	@test -n "$(TEST_DATABASE_URL)" || (echo 'TEST_DATABASE_URL is required' && exit 1)
	go test -race -count=1 ./...
check:
	@test -z "$$(gofmt -l $$(find . -name '*.go'))" || (gofmt -l $$(find . -name '*.go'); exit 1)
	go vet ./...
	go test -race ./...
migrate-up:
	@./scripts/with-env.sh sh -c 'test -n "$$DATABASE_URL" || { echo "DATABASE_URL is required; create .env from .env.example or export DATABASE_URL" >&2; exit 1; }; exec goose -dir migrations postgres "$$DATABASE_URL" up'
migrate-down:
	@./scripts/with-env.sh sh -c 'test -n "$$DATABASE_URL" || { echo "DATABASE_URL is required; create .env from .env.example or export DATABASE_URL" >&2; exit 1; }; exec goose -dir migrations postgres "$$DATABASE_URL" down'
migrate-status:
	@./scripts/with-env.sh sh -c 'test -n "$$DATABASE_URL" || { echo "DATABASE_URL is required; create .env from .env.example or export DATABASE_URL" >&2; exit 1; }; exec goose -dir migrations postgres "$$DATABASE_URL" status'
db-up:
	docker compose up -d postgres
db-down:
	docker compose stop postgres
