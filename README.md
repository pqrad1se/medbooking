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
