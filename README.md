# GoStudyLinkService

Учебный HTTP-сервис для сокращения ссылок на Go. REST API для создания коротких кодов, учёта переходов и управления ссылками.

## Возможности

- Создание короткой ссылки из длинного URL (nanoid, 10 символов)
- Получение ссылки с инкрементом счётчика посещений
- Статистика без инкремента visits
- Список ссылок с пагинацией
- Удаление ссылок
- In-memory LRU-кэш для stats
- SQLite, автоприменение схемы при старте
- Graceful shutdown, request timeout, recovery middleware

## Требования

- Go 1.26+
- CGO (для `github.com/mattn/go-sqlite3`)

## Быстрый старт

```bash
export DB_CONNECTION_URI="file:./links.db?cache=shared&_journal_mode=WAL"
export HTTP_PORT=8265

go run ./cmd/server
```

Схема БД применяется автоматически из `internal/database/ddl.sql`.

## Конфигурация

| Переменная | Обязательна | По умолчанию | Описание |
|------------|-------------|--------------|----------|
| `DB_CONNECTION_URI` | да | — | DSN SQLite ([формат](https://github.com/mattn/go-sqlite3#connection-string)) |
| `HTTP_PORT` | нет | `8265` | Порт HTTP-сервера |

Пример для локальной разработки:

```bash
export DB_CONNECTION_URI="file:./links.db?cache=shared&_journal_mode=WAL"
export HTTP_PORT=8265
```

## API

Базовый URL: `http://localhost:8265`

### Создать ссылку

```http
POST /links
Content-Type: application/json

{"url": "https://example.com/long/path"}
```

```bash
curl -s -X POST http://localhost:8265/links \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com/long/path"}'
```

Ответ `200 OK`:

```json
{"short_code": "V1StGXR8_Z"}
```

Ошибки: `400` (невалидный JSON), `422` (невалидный URL).

### Получить ссылку (с инкрементом visits)

```http
GET /links/{short_code}
```

```bash
curl -s http://localhost:8265/links/V1StGXR8_Z
```

Ответ `200 OK`:

```json
{"url": "https://example.com/long/path", "visits": 1}
```

Ошибка: `404` — ссылка не найдена.

### Статистика (без инкремента visits)

```http
GET /links/{short_code}/stats
```

```bash
curl -s http://localhost:8265/links/V1StGXR8_Z/stats
```

Ответ `200 OK`:

```json
{
  "short_code": "V1StGXR8_Z",
  "url": "https://example.com/long/path",
  "created_at": "2026-06-25T12:00:00+03:00",
  "visits": 1
}
```

### Список ссылок

```http
GET /links?limit=10&offset=0
```

```bash
curl -s 'http://localhost:8265/links?limit=10&offset=0'
```

Параметры `limit` и `offset` опциональны. Если `limit=0`, возвращаются все записи.

### Удалить ссылку

```http
DELETE /links/{short_code}
```

```bash
curl -s -X DELETE http://localhost:8265/links/V1StGXR8_Z -i
```

Ответ: `204 No Content`. DELETE идемпотентен — отсутствующая ссылка тоже даёт `204`.

## Архитектура

```
HTTP Handler → Service → Repository → SQLite
                ↓
            LRU Cache
```

| Пакет | Назначение |
|-------|------------|
| `cmd/server` | Точка входа, DI, graceful shutdown |
| `internal/handler` | Маршруты, JSON, middleware |
| `internal/service` | Бизнес-логика, генерация short code, кэш |
| `internal/repository` | SQL через sqlx |
| `internal/cache` | In-memory LRU-кэш |
| `internal/database` | DDL и применение схемы |

## Тесты

```bash
go test ./...
```

Покрыты слои `cache`, `repository`, `service`, `handler` (SQLite in-memory).

## Пример
![Пример работы](docs/workflow.gif)