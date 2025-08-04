# Переменные
BINARY_NAME=mortgage-calculator
DOCKER_IMAGE=mortgage-calculator
CONTAINER_NAME=mortgage-calculator-container

# Команды для тестов
.PHONY: test
test:
	export PATH=/usr/local/go/bin:$$PATH && go test -v -race -coverprofile=coverage.out -mod=vendor ./...
	export PATH=/usr/local/go/bin:$$PATH && go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

.PHONY: test-coverage
test-coverage:
	export PATH=/usr/local/go/bin:$$PATH && go test -v -coverprofile=coverage.out -mod=vendor ./... && export PATH=/usr/local/go/bin:$$PATH && go tool cover -func=coverage.out

.PHONY: lint
lint:
	export PATH=/usr/local/go/bin:$$PATH && export PATH=$$PATH:$$(go env GOPATH)/bin && golangci-lint run -v

.PHONY: build
build:
	export PATH=/usr/local/go/bin:$$PATH && go build -mod=vendor -o bin/$(BINARY_NAME) ./cmd/server

.PHONY: docker-build
docker-build:
	docker build -t $(DOCKER_IMAGE) .

.PHONY: docker-run
docker-run:
	docker run --name $(CONTAINER_NAME) -p 8080:8080 $(DOCKER_IMAGE)

.PHONY: docker-stop
docker-stop:
	docker stop $(CONTAINER_NAME) || true
	docker rm $(CONTAINER_NAME) || true

.PHONY: run
run:
	export PATH=/usr/local/go/bin:$$PATH && go run -mod=vendor ./cmd/server

.PHONY: clean
clean:
	export PATH=/usr/local/go/bin:$$PATH && go clean
	rm -rf bin/
	rm -f coverage.out coverage.html

.PHONY: vendor
vendor:
	export PATH=/usr/local/go/bin:$$PATH && go mod vendor
	@echo "Dependencies vendored successfully"

.PHONY: vendor-update
vendor-update:
	export PATH=/usr/local/go/bin:$$PATH && go mod tidy && go mod vendor
	@echo "Dependencies updated and vendored successfully"

# Команда по умолчанию
.PHONY: all
all: clean test lint build 