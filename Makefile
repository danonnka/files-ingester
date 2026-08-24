BIN_DIR := ./bin
LOG_DIR := ./logs

.PHONY: build run run-demo stop clean

build:
	@echo "🔨 Сборка сервисов..."
	mkdir -p $(BIN_DIR)

	go build -o $(BIN_DIR)/orchestrator ./cmd/orchestrator
	go build -o $(BIN_DIR)/producer ./cmd/file-adapter
	go build -o $(BIN_DIR)/consumer-iron ./cmd/parser/iron
	go build -o $(BIN_DIR)/consumer-all ./cmd/parser/all-materials
	go build -o $(BIN_DIR)/generator ./cmd/tools/generator

	@echo "✅ Сборка завершена"

# 🚀 Запуск системы БЕЗ генератора
run: build
	@echo "🚀 Запуск сервисов..."

	mkdir -p $(LOG_DIR)

	# Запускаем без перенаправления stdout — логгер сам пишет в файлы
	$(BIN_DIR)/orchestrator &
	$(BIN_DIR)/producer &
	$(BIN_DIR)/consumer-iron &
	$(BIN_DIR)/consumer-all &

	@echo "✅ Основные сервисы запущены"
	@echo "📁 Логи пишутся в папку $(LOG_DIR)/"

# 🚀 Запуск системы С генератором (demo режим)
run-demo: build
	@echo "🚀 Запуск сервисов (demo mode)..."

	mkdir -p $(LOG_DIR)

	$(BIN_DIR)/orchestrator &
	$(BIN_DIR)/producer &
	$(BIN_DIR)/consumer-iron &
	$(BIN_DIR)/consumer-all &
	$(BIN_DIR)/generator &

	@echo "✅ Все сервисы включая generator запущены"
	@echo "📁 Логи пишутся в папку $(LOG_DIR)/"

stop:
	@echo "🛑 Остановка сервисов..."
	pkill orchestrator || true
	pkill producer || true
	pkill consumer-iron || true
	pkill consumer-all || true
	pkill generator || true
	@echo "✅ Сервисы остановлены"

clean:
	@echo "🧹 Очистка..."
	rm -rf $(BIN_DIR)
	rm -rf $(LOG_DIR)
	@echo "✅ Очистка завершена"