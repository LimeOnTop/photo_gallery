.PHONY: build run test clean docker-build docker-up docker-down docker-logs help

# Переменные
BINARY_NAME=photo_gallery
DOCKER_IMAGE=photo_gallery
DOCKER_CONTAINER=photo_gallery

# Сборка приложения
build:
	@echo "Building application..."
	@go build -o $(BINARY_NAME) .
	@echo "Build complete: $(BINARY_NAME)"

# Запуск приложения
run: build
	@echo "Running application..."
	@./$(BINARY_NAME)

# Запуск тестов
test:
	@echo "Running tests..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Запуск тестов с покрытием
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out

# Очистка артефактов сборки
clean:
	@echo "Cleaning..."
	@rm -f $(BINARY_NAME)
	@rm -f *.db
	@rm -f *.out
	@rm -f coverage.html
	@rm -rf uploads previews test_* data
	@echo "Clean complete"

# Установка зависимостей
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

# Форматирование кода
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Проверка кода линтером
lint:
	@echo "Linting code..."
	@go vet ./...

# Сборка Docker образа
docker-build:
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE) .
	@echo "Docker image built: $(DOCKER_IMAGE)"

# Запуск через docker-compose
docker-up:
	@echo "Starting services with docker-compose..."
	@docker-compose up -d
	@echo "Services started"

# Остановка docker-compose
docker-down:
	@echo "Stopping services..."
	@docker-compose down
	@echo "Services stopped"

# Просмотр логов docker-compose
docker-logs:
	@docker-compose logs -f

# Пересборка и запуск docker-compose
docker-restart: docker-down docker-build docker-up

# Полная очистка (включая Docker)
clean-all: clean
	@echo "Cleaning Docker artifacts..."
	@docker-compose down -v 2>/dev/null || true
	@docker rmi $(DOCKER_IMAGE) 2>/dev/null || true
	@echo "Full clean complete"

# Справка
help:
	@echo "Available commands:"
	@echo "  build          - Build the application"
	@echo "  run            - Build and run the application"
	@echo "  test           - Run tests with coverage report"
	@echo "  test-coverage  - Run tests and show coverage"
	@echo "  clean          - Clean build artifacts"
	@echo "  deps           - Download and tidy dependencies"
	@echo "  fmt            - Format code"
	@echo "  lint           - Run linter"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-up      - Start services with docker-compose"
	@echo "  docker-down    - Stop services"
	@echo "  docker-logs    - View docker-compose logs"
	@echo "  docker-restart - Rebuild and restart services"
	@echo "  clean-all      - Full clean including Docker"
	@echo "  help           - Show this help message"

