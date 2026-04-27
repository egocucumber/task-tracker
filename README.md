# task-tracker

REST API для управления задачами. Каждый пользователь видит только свои задачи.

## Стек

- Go 1.22, Gin
- PostgreSQL 16
- JWT-аутентификация

## Запуск через Docker

```bash
make up
```

Поднимает приложение и базу данных. Миграции применяются автоматически при старте контейнера PostgreSQL.

Остановить:

```bash
make down
```

## Локальный запуск

Нужна запущенная PostgreSQL и заданные переменные окружения:

```bash
export POSTGRES_URL=postgres://postgres:postgres@localhost:5432/tasktracker?sslmode=disable
export JWT_SECRET=your-secret
go run ./cmd/server
```

## Переменные окружения

| Переменная        | По умолчанию                                                          | Описание                    |
|-------------------|-----------------------------------------------------------------------|-----------------------------|
| PORT              | 8080                                                                  | Порт сервера                |
| POSTGRES_URL      | postgres://postgres:postgres@localhost:5432/tasktracker?sslmode=disable | Строка подключения к БД     |
| JWT_SECRET        | change-me-in-production                                               | Секрет для подписи токенов  |
| JWT_EXPIRY_HOURS  | 24                                                                    | Время жизни токена (часы)   |

## API

### Аутентификация

```
POST /auth/register   {"email": "...", "password": "..."}  -> {"token": "..."}
POST /auth/login      {"email": "...", "password": "..."}  -> {"token": "..."}
```

Все остальные маршруты требуют заголовок:

```
Authorization: Bearer <token>
```

### Задачи

```
POST   /tasks           создать задачу
GET    /tasks           список задач (фильтры: ?status=todo&priority=high)
GET    /tasks/:id       получить задачу
PUT    /tasks/:id       обновить задачу
DELETE /tasks/:id       удалить задачу
```

**Поля задачи:**

| Поле        | Тип    | Значения                        |
|-------------|--------|---------------------------------|
| title       | string | обязательное                    |
| description | string |                                 |
| status      | string | `todo`, `in_progress`, `done`   |
| priority    | string | `low`, `medium`, `high`         |
| due_at      | string | RFC 3339                        |

## Тесты

```bash
make test
```

## Сборка бинаря

```bash
make build   # -> bin/server
```
