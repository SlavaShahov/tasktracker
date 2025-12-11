.PHONY: build run test clean install tidy

BINARY_NAME=tasktracker
BUILD_DIR=bin

tidy:
	@echo "📦 Очистка зависимостей..."
	@go mod tidy

build: tidy
	@echo "🔨 Сборка проекта..."
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/tasktracker

run:
	@echo "🚀 Запуск..."
	@./$(BUILD_DIR)/$(BINARY_NAME)

dev:
	@echo "⚡ Быстрый запуск..."
	@go run ./cmd/tasktracker

test:
	@echo "🧪 Тестирование..."
	@go test ./...

clean:
	@echo "🧹 Очистка..."
	@rm -rf $(BUILD_DIR)

install: build
	@echo "📦 Установка..."
	@sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/
	@echo "✅ Установлено в /usr/local/bin/$(BINARY_NAME)"