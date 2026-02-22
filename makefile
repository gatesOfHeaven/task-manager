# -----------------------------
# Переменные
# -----------------------------

APP_NAME=task-manager

# -----------------------------
# Локальная разработка
# -----------------------------

## Генерация sqlc кода
sqlc:
	sqlc generate

## Запуск приложения локально (без Docker)
run:
	go run main.go

## Сборка бинарника локально
build:
	go build -o main .

# -----------------------------
# Docker
# -----------------------------

## Собрать контейнер
docker-build:
	docker-compose build

## Запустить контейнеры
docker-up:
	docker-compose up

## Запустить с пересборкой
docker-up-build:
	docker-compose up --build

## Остановить контейнеры
docker-down:
	docker-compose down

## Логи
docker-logs:
	docker-compose logs -f

# -----------------------------
# Полный dev-цикл
# -----------------------------

## Генерация + запуск с пересборкой
dev:
	docker-compose run --rm sqlc
	docker-compose up
