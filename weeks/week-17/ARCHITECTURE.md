# Архитектура bookings-s19

`project_code`: `bookings-s19`

Проект `bookings-s19` — сервис бронирования переговорок. В системе два прикладных сервиса:

1. `bookings-svc-s19` — основной сервис бронирования.
2. `notification` — сервис уведомлений о созданных бронях.

Gateway сделан через nginx. Он принимает внешние запросы с префиксом `/api` и проксирует их в `bookings-svc-s19`.

## Схема

```text
client
  |
  v
nginx gateway :8080
  |
  v
bookings-svc-s19 :8152 ----> PostgreSQL
  |
  v
Kafka topic booking-events
  |
  v
notification :8160
```

## Сервисы

### bookings-svc-s19

Основной Go-сервис. Он хранит пользователей, комнаты, расписания, слоты и бронирования.

Внешний REST API идет через gateway:

- `POST /api/bookings/create`
- `POST /api/bookings`
- `GET /api/bookings/list`
- `GET /api/bookings`
- `GET /api/bookings/my`
- `POST /api/bookings/{bookingId}/cancel`

Сам сервис внутри контейнерной сети слушает порт `8152`.

База данных: PostgreSQL.

### notification

Отдельный Go-сервис. Он читает события из Kafka topic `booking-events` и пишет уведомления в лог.

Сервис не вызывается напрямую при создании брони. Если notification временно не работает, бронь все равно создается, а событие остается в Kafka.

### Kafka

Kafka используется для слабой связности между сервисом бронирования и сервисом уведомлений.

Событие `booking.created` публикуется после успешной записи брони в PostgreSQL.

### Gateway

Gateway сделан на nginx. Он снимает префикс `/api`:

```text
/api/bookings/create -> /bookings/create
```

## Технологии

- Go 1.22
- PostgreSQL 16
- Kafka
- nginx
- Docker Compose
- Helm
- GitHub Actions

## Надежность

- `bookings-svc-s19` не зависит от прямого ответа notification-сервиса.
- Kafka отделяет создание брони от отправки уведомления.
- В PostgreSQL есть уникальный индекс на активную бронь слота.
- У сервисов есть `/health` для healthcheck.
- Логи пишутся через `slog` в JSON.

## Запуск

```bash
cd weeks/week-17/room-booking-service
make up
```

Gateway будет доступен на `http://localhost:8080`.

Проверка:

```bash
make test WEEK=17
```
