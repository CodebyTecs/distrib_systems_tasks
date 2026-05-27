# bookings-s19

Финальный проект для week-17. Это система бронирования переговорок.

## Стек

- Go 1.22
- PostgreSQL 16
- Kafka
- nginx gateway
- Docker Compose
- Helm
- JWT (HS256)

## Сервисы

- `bookings-svc-s19` — основной сервис бронирования, порт `8152`.
- `notification` — сервис уведомлений, читает Kafka topic `booking-events`.
- `gateway` — nginx, внешний порт `8080`, префикс `/api`.

## Что реализовано

### Основные endpoint'ы

- `GET /_info`
- `POST /dummyLogin`
- `GET /rooms/list`
- `POST /rooms/create`
- `POST /rooms/{roomId}/schedule/create`
- `GET /rooms/{roomId}/slots/list`
- `POST /bookings/create`
- `POST /bookings`
- `GET /bookings/list`
- `GET /bookings`
- `GET /bookings/my`
- `POST /bookings/{bookingId}/cancel`
- `GET /health`

### Дополнительные возможности

- `POST /register` и `POST /login` с хранением пользователя в БД
- Хеширование паролей через `bcrypt`
- `createConferenceLink` в `POST /bookings/create` через mock conference service
- `Makefile` с `make seed`
- Swagger-генерация из аннотаций в коде (`make swagger`)
- Нагрузочное тестирование наиболее нагруженного endpoint (`/rooms/{roomId}/slots/list`)
- Kafka event `booking.created` после создания брони
- notification service, который читает события и пишет их в лог

## Архитектура

Проект сделан в стиле clean architecture:

- `internal/domain` — сущности и доменные ошибки
- `internal/service` — бизнес-логика
- `internal/ports` — интерфейсы зависимостей
- `internal/repository/postgres` — PostgreSQL репозитории
- `internal/repository/memory` — in-memory реализации для unit/load тестов
- `internal/handlers` — HTTP handlers
- `internal/adapters/http` — роутинг, middleware, DTO/response
- `internal/adapters/jwt` — токены
- `internal/adapters/conference` — mock внешнего conference сервиса
- `internal/adapters/kafka` — отправка событий в Kafka
- `cmd/server` — запуск API
- `cmd/notification` — запуск сервиса уведомлений
- `cmd/seed` — заполнение БД тестовыми данными
- `cmd/loadtest` — нагрузочный прогон
- `docs/swagger` — сгенерированная swagger-документация

## Ключевые решения

1. Слоты создаются лениво при `GET /rooms/{roomId}/slots/list?date=...` по расписанию комнаты.
2. `slotId` стабильный: детерминированный UUID из `roomId + start + end`, слот сохраняется в БД.
3. В БД стоит частичный уникальный индекс на активную бронь слота (`uq_bookings_slot_active`).
4. Отмена брони идемпотентна: повторный cancel возвращает `200` и текущее состояние.
5. `GET /bookings/my` возвращает только будущие брони (`slot.start >= now`).
6. `register/login` работают с `bcrypt` и JWT.
7. `createConferenceLink=true` вызывает mock conference service.
8. Поведение при сбоях conference service: бронь не создается, возвращается `500 INTERNAL_ERROR`.
9. Notification не вызывается напрямую. Сервис бронирования пишет событие в Kafka.
10. Ошибка публикации события логируется, но не ломает создание брони.

## Запуск

### Через Docker Compose

```bash
make up
```

`make up` сначала собирает linux-бинарники в `bin/`, потом запускает Docker Compose.

Gateway доступен на `http://localhost:8080`.

Пример внешнего пути:

```bash
POST http://localhost:8080/api/bookings/create
```

Сам сервис бронирования доступен на `http://localhost:8152`.

Notification healthcheck:

```bash
GET http://localhost:8160/health
```

Остановить:

```bash
make down
```

Посмотреть логи сервисов:

```bash
make logs
```

### Заполнение БД тестовыми данными

```bash
make seed
```

Seed создает/обновляет:

- пользователя `admin@dummy.local / admin123`
- пользователя `user@dummy.local / user123`
- 2 переговорки
- 2 расписания

## Swagger

Сгенерировать OpenAPI из аннотаций:

```bash
make swagger
```

Результат:

- `docs/swagger/swagger.yaml`
- `docs/swagger/swagger.json`

## Проверки качества

Тесты:

```bash
make test
```

Покрытие:

```bash
make test-cover
```

Линтер:

```bash
make lint
```

Текущее покрытие проекта: `40.9%`.

Проверить docker compose:

```bash
docker compose config
```

Проверить Helm:

```bash
helm lint chart
helm template bookings-release chart
```

## Нагрузочное тестирование

Тестировался endpoint `GET /rooms/{roomId}/slots/list` как один из самых нагруженных в сервисе.

Команда:

```bash
make load-test
```

Параметры по умолчанию:

- `LOADTEST_REQUESTS=500`
- `LOADTEST_CONCURRENCY=20`
- `LOADTEST_TARGET_RPS=500`

Ограничения:

- максимальное число запросов в одном прогоне: `500`
- максимальная concurrency: `100`
- максимальный target RPS: `500`

Результаты прогона от 2026-03-25:

- requests: `500`
- concurrency: `20`
- duration: `1.000358458s`
- success rate: `100.00%`
- RPS: `499.82`
- latency avg: `88.467µs`
- latency p50: `77.209µs`
- latency p95: `186.25µs`
- latency p99: `290.791µs`
- status codes: `200: 500`
