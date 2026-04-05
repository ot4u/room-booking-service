# Room Booking Service

Сервис бронирования переговорок на Go и PostgreSQL.  
Проект реализован как backend-сервис с HTTP API, миграциями, SQLC, Swagger-документацией, Docker Compose, а также unit, integration, E2E и load тестами.

## О проекте

### Цель

Сервис решает задачу управления переговорками и бронирования временных слотов:

- администратор создаёт переговорки
- администратор задаёт расписание переговорки
- система заранее генерирует 30-минутные слоты
- пользователь получает список доступных слотов по комнате и дате
- пользователь создаёт и отменяет бронь
- администратор получает список всех броней с пагинацией

### Основные возможности

- JWT-аутентификация
- обязательный тестовый эндпоинт `POST /dummyLogin`
- создание переговорок только для `admin`
- создание расписания только один раз для комнаты
- генерация слотов фиксированной длины `30 минут`
- просмотр доступных слотов по комнате и дате
- создание брони только пользователем `user`
- идемпотентная отмена своей брони
- просмотр будущих броней текущего пользователя
- просмотр всех броней с пагинацией для `admin`
- Swagger / OpenAPI документация
- seed-наполнение БД тестовыми данными
- unit, integration, e2e и нагрузочные тесты

## Архитектура

Проект использует чистую архитектуру со слоями:

```text
HTTP / Echo handlers
        |
        v
   Service layer
   бизнес-логика
        |
        v
 Repository layer
   SQLC queries
        |
        v
   PostgreSQL
```

### Слои приложения

- `internal/handler`  
  HTTP-хендлеры, разбор запросов, формирование ответов, работа с transport-DTO
- `internal/service`  
  бизнес-логика, валидации, транзакции, правила бронирования и расписаний
- `internal/repository`  
  доступ к данным через SQLC-сгенерированные запросы
- `internal/database`  
  миграции, пул соединения, SQL-запросы и сгенерированный-код SQLC
- `internal/auth`  
  JWT, dummy-пользователи
- `internal/middleware`  
  JWT middleware и извлечение claims
- `cmd/app`  
  точка входа приложения
- `cmd/seed`  
  наполнение БД тестовыми данными

### Ключевые проектные решения

- Слоты генерируются заранее на окно `SLOT_GENERATION_DAYS`.
- Вся работа со временем ведётся в UTC.
- Самый нагруженный endpoint `GET /rooms/{roomId}/slots/list` оптимизирован под read-heavy сценарий.
- Генерация ссылки на конференцию изолирована через интерфейс провайдера.

## Технологии

- Go
- Echo
- PostgreSQL 
- SQLC
- Goose
- Docker Compose
- Testcontainers
- Vegeta
- Swaggo / Swagger

## Требования и зависимости

### Опциональные инструменты для разработки

Устанавливаются через:

```bash
make install_tools
```

Список:

- `sqlc`
- `goose`
- `golangci-lint`
- `mockery`
- `oapi-codegen`
- `swag`
- `vegeta`


## Запуск проекта

### Запуск через Docker Compose

```bash
make up
```

После запуска:

- API доступен по адресу `http://localhost:8080`
- healthcheck: `GET /_info`
- Swagger UI: `http://localhost:8080/swagger`

Проверка:

```bash
curl -i http://localhost:8080/_info
```


Конфигурация читается из переменных окружения в [config.go](internal/config/config.go).

## Конфигурация

Основные переменные окружения:

| Переменная | Назначение | Значение по умолчанию |
| --- | --- | --- |
| `SERVER_PORT` | HTTP-порт сервиса | `8080` |
| `SERVER_ADDR` | Полный bind-адрес | вычисляется из `SERVER_PORT` |
| `DB_HOST` | Хост PostgreSQL | `localhost` |
| `DB_PORT` | Порт PostgreSQL | `5432` |
| `DB_USER` | Пользователь PostgreSQL | `postgres` |
| `DB_PASSWORD` | Пароль PostgreSQL | `password` |
| `DB_NAME` | Имя БД | `room_booking` |
| `DATABASE_URL` | Полный DSN PostgreSQL | собирается из DB-переменных |
| `JWT_SECRET` | Секрет JWT | обязателен для основного приложения |
| `JWT_TTL` | TTL токена | `24h` |
| `LOG_LEVEL` | Уровень логирования | `info` |
| `SLOT_GENERATION_DAYS` | Окно генерации слотов вперёд | `90` |

## Примеры использования API

### Получить тестовый JWT для `admin`

```bash
curl -s \
  -X POST http://localhost:8080/dummyLogin \
  -H "Content-Type: application/json" \
  -d '{"role":"admin"}'
```

### Получить тестовый JWT для `user`

```bash
curl -s \
  -X POST http://localhost:8080/dummyLogin \
  -H "Content-Type: application/json" \
  -d '{"role":"user"}'
```

### Создать переговорку

```bash
curl -s \
  -X POST http://localhost:8080/rooms/create \
  -H "Authorization: Bearer <ADMIN_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Board Room",
    "description": "Основная переговорка",
    "capacity": 8
  }'
```

### Создать расписание

```bash
curl -s \
  -X POST http://localhost:8080/rooms/<ROOM_ID>/schedule/create \
  -H "Authorization: Bearer <ADMIN_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "roomId": "<ROOM_ID>",
    "daysOfWeek": [1,2,3,4,5],
    "startTime": "09:00",
    "endTime": "18:00"
  }'
```

### Получить доступные слоты

```bash
curl -s \
  "http://localhost:8080/rooms/<ROOM_ID>/slots/list?date=2026-03-25" \
  -H "Authorization: Bearer <USER_TOKEN>"
```

### Создать бронь

```bash
curl -s \
  -X POST http://localhost:8080/bookings/create \
  -H "Authorization: Bearer <USER_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "slotId": "<SLOT_ID>",
    "createConferenceLink": true
  }'
```

### Отменить бронь

```bash
curl -s \
  -X POST http://localhost:8080/bookings/<BOOKING_ID>/cancel \
  -H "Authorization: Bearer <USER_TOKEN>"
```

## Документация

### Swagger / OpenAPI

- Swagger UI: `GET /swagger`
- JSON-спецификация: `GET /swagger.json`
- YAML-спецификация: `GET /swagger.yaml`
- исходный контракт: [api.yaml](api.yaml)
- сгенерированные артефакты: [docs/swagger.json](docs/swagger.json), [docs/swagger.yaml](docs/swagger.yaml)

## Наполнение БД тестовыми данными

Для основного Compose-окружения:

```bash
make seed
```

Для тестового окружения:

```bash
make seed-test
```

Seed создаёт данные под интеграционные и нагрузочные сценарии:

- до `50` переговорок
- около `1000` слотов на рабочий день
- до `10000` пользователей
- около `100000` броней

## Тестирование

### Общий сценарий тестирования

```bash
make tests
```

### Unit-тесты

```bash
make test-unit
```

### Интеграционные тесты

Интеграционные тесты используют реальный PostgreSQL через `testcontainers` и реальный HTTP-слой через `httptest`:

```bash
make test-integration
```

### E2E-тесты

Запустить E2E:

```bash
make test-e2e
```

### Нагрузочные тесты

Запуск:

```bash
make test-load
```

Нагрузочный тест бьёт в самый важный endpoint:

- `GET /rooms/{roomId}/slots/list?date=YYYY-MM-DD`

Целевые SLI:

- `100 RPS`
- `success rate >= 99.9%`
- `p95 <= 200ms`

## Сборка, проверка и деплой

### Сборка

```bash
go build ./cmd/app
```

### Форматирование

```bash
make format
```

### Линтер

```bash
make lint
```

### Деплой

В рамках задания основной способ деплоя — Docker Compose:

```bash
docker compose up --build -d
```

## Структура проекта

```text
cmd/
  app/        точка входа приложения
  seed/       seed-команда для заполнения БД

internal/
  auth/       JWT и dummy-идентификаторы
  conference/ провайдер ссылки на конференцию
  config/     конфигурация из env
  database/   миграции, SQL-запросы, SQLC, пул БД
  domain/     доменные сущности
  handler/    HTTP-хендлеры и transport-структуры
  middleware/ middleware авторизации
  repository/ доступ к данным
  service/    бизнес-логика

tests/
  e2e/         end-to-end тесты через публичный HTTP API
  integration/ интеграционные тесты с реальными зависимостями
  loadtest/    нагрузочный CLI и отчёты
  mocks/       сгенерированные моки для unit-тестов
  unit/        unit-тесты сервисного слоя

docs/
  Swagger / OpenAPI артефакты

scripts/
  вспомогательные скрипты запуска тестов
```


Дополнительные материалы:

- описание API: [api.yaml](api.yaml)