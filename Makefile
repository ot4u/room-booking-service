up:
	docker compose up --build -d

install: install_tools
	go mod tidy

seed:
	docker compose exec -T room-booking-service go run cmd/seed/main.go

seed-test: 
	docker compose -p tests exec -T room-booking-service go run cmd/seed/main.go

stop:
	docker compose stop

down:
	docker compose down

test-up:
	docker compose -f tests/docker-compose.e2e.yaml up --build -d

test-down:
	docker compose -f tests/docker-compose.e2e.yaml down

.PHONY: tests
tests:
	chmod +x scripts/run_tests.sh
	bash scripts/run_tests.sh

test-unit:
	go test -v -coverpkg=./internal/service/... ./tests/unit/service/...

test-integration:
	go test -v ./tests/integration/...

test-e2e: test-up
	go test ./tests/e2e
	docker compose -f tests/docker-compose.e2e.yaml down -v

test-load: test-up seed-test
	go run ./tests/loadtest \
  -base-url http://localhost:8081 \
  -rps 100 \
  -duration 30s \
  -rooms 50 \
  -users 1000
	docker compose -f tests/docker-compose.e2e.yaml down -v

format:
	go fmt ./...

gen_sqlc:
	sqlc generate

gen-swagger:
	mkdir -p docs
	@if command -v swag >/dev/null 2>&1; then \
		swag init -g cmd/app/main.go -o docs --parseDependency --parseInternal; \
	else \
		cp api.yaml docs/swagger.yaml; \
		ruby -e 'require "yaml"; require "json"; require "date"; data = YAML.safe_load(File.read("api.yaml"), permitted_classes: [Date, Time], aliases: true); File.write("docs/swagger.json", JSON.pretty_generate(data))'; \
	fi

clean:
	rm -rf ./bin
	rm -rf ./tests/loadtest/reports

install_tools:
	go install github.com/tsenart/vegeta@latest
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	go install github.com/pressly/goose/v3/cmd/goose@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/vektra/mockery/v2@latest
	go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
	go install github.com/swaggo/swag/cmd/swag@latest

lint:
	golangci-lint run --fix
