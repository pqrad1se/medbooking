# MedBooking

REST API для записи к специалистам. Учебный проект по дисциплине
«Разработка серверных приложений», вариант 7.

Велишаев И., И-2-23

Архитектура и схема БД: [ARCHITECTURE.md](ARCHITECTURE.md)

## Запуск

```bash
cp .env.example .env
go run ./cmd/app
curl http://localhost:8080/api/v1/health
```

## Docker

```bash
docker build -t medbooking:latest .
docker run --name medbooking -d -p 8080:8080 -e HTTP_PORT=8080 medbooking:latest
curl http://localhost:8080/api/v1/health
docker logs medbooking
docker stop medbooking && docker rm medbooking
```

## Docker Compose (postgres + миграции + приложение)

```bash
cp .env.example .env
docker compose up --build -d
docker compose ps -a
curl -i http://localhost:8080/api/v1/health
```

Откат и повторное применение миграции:

```bash
docker compose run --rm migrate -path=/migrations \
  -database "postgres://medbooking:change_me@db:5432/medbooking?sslmode=disable" down 1
docker compose run --rm migrate -path=/migrations \
  -database "postgres://medbooking:change_me@db:5432/medbooking?sslmode=disable" up
```

## Тесты репозиториев (нужен запущенный docker compose)

```bash
docker compose exec db psql -U medbooking -d medbooking -c "CREATE DATABASE medbooking_test"
docker compose run --rm migrate -path=/migrations \
  -database "postgres://medbooking:change_me@db:5432/medbooking_test?sslmode=disable" up

export TEST_DATABASE_URL="postgres://medbooking:change_me@localhost:5433/medbooking_test?sslmode=disable"
go test -tags=integration -v ./internal/repository/...
```

## ЛР 7

```bash
docker compose up --build -d
docker compose exec -T db psql -U medbooking -d medbooking < scripts/seed.sql
go test ./...
```

`scripts/seed.sql` добавляет клиента, двух специалистов с графиком пн–пт 09:00–18:00 и три процедуры.

Пример записи на приём:

```bash
curl -i -X POST http://localhost:8080/api/v1/appointments -H "Content-Type: application/json" \
  -d '{"clientId":"11111111-1111-1111-1111-111111111111","specialistId":"aaaaaaaa-0000-0000-0000-000000000001","procedureId":"bbbbbbbb-0000-0000-0000-000000000001","startAt":"2027-01-12T10:00:00+03:00"}'
```

## ЛР 8. Ошибки

Все ошибки API возвращаются в одном формате, в каждом ответе есть заголовок `X-Request-ID`:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "request validation failed",
    "details": [{"field": "price", "issue": "must be greater than or equal to 0"}],
    "requestId": "0653996f-bc40-4ce1-b02d-e25d010c3ef7",
    "timestamp": "2026-12-01T20:51:49Z"
  }
}
```

Коды: `VALIDATION_ERROR`, `MALFORMED_JSON`, `INVALID_INPUT` (400), `NOT_FOUND` (404),
`CONFLICT` (409), `INTERNAL_ERROR` (500). Для 500 клиент получает только общее
сообщение, текст ошибки и стек пишутся в журнал с тем же `request_id`.

Тесты: `go test ./...`
