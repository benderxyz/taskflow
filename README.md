# TaskFlow

REST API для управления задачами с JWT авторизацией и WebSocket уведомлениями в реальном времени.

## Возможности

- Регистрация и авторизация с JWT токенами
- CRUD операции для задач
- Фильтрация задач по статусу и приоритету
- WebSocket уведомления в реальном времени
- Docker поддержка

## Стек

- Go 1.21
- PostgreSQL 15
- JWT авторизация
- WebSocket (gorilla/websocket)
- Docker & Docker Compose

## API Endpoints

### Авторизация

- `POST /auth/register` — регистрация
- `POST /auth/login` — логин, получение токенов
- `GET /auth/me` — текущий пользователь (требует авторизации)

### Задачи

- `POST /tasks` — создать задачу (требует авторизации)
- `GET /tasks` — список задач (требует авторизации)
- `GET /tasks/{id}` — получить задачу (требует авторизации)
- `PUT /tasks/{id}` — обновить задачу (требует авторизации)
- `DELETE /tasks/{id}` — удалить задачу (требует авторизации)

### WebSocket

- `GET /ws` — WebSocket подключение (требует авторизации)

### Health

- `GET /health` — проверка работоспособности

## Запуск

### Через Docker Compose

```bash
docker-compose up -d
```

Сервер будет доступен на `http://localhost:8080`

### Локально

1. Установка зависимостей:
```bash
go mod download
```

2. Копирование `.env.example` в `.env`:
```bash
cp .env.example .env
```

3. Миграции:
```bash
psql -U postgres -d taskflow -f migrations/001_init.sql
```

4. Запуск:
```bash
go run cmd/api/main.go
```

## Примеры

### Регистрация

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123","name":"Иван Иванов"}'
```

### Логин

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

### Создание задачи

```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -d '{"title":"Моя задача","description":"Описание задачи","priority":"high"}'
```

### Список задач

```bash
curl -X GET "http://localhost:8080/tasks?status=todo&priority=high" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

### WebSocket

```javascript
const ws = new WebSocket('ws://localhost:8080/ws?token=YOUR_ACCESS_TOKEN');

ws.onmessage = (event) => {
  const message = JSON.parse(event.data);
  console.log('Получено:', message);
};
```

## Переменные окружения

- `SERVER_PORT` — порт сервера (по умолчанию: 8080)
- `SERVER_HOST` — хост сервера (по умолчанию: 0.0.0.0)
- `DB_HOST` — хост базы данных (по умолчанию: localhost)
- `DB_PORT` — порт базы данных (по умолчанию: 5432)
- `DB_USER` — пользователь БД (по умолчанию: postgres)
- `DB_PASSWORD` — пароль БД (по умолчанию: postgres)
- `DB_NAME` — имя базы данных (по умолчанию: taskflow)
- `DB_SSLMODE` — SSL режим БД (по умолчанию: disable)
- `JWT_SECRET` — секретный ключ JWT
- `JWT_ACCESS_EXPIRY` — срок действия access токена (по умолчанию: 15m)
- `JWT_REFRESH_EXPIRY` — срок действия refresh токена (по умолчанию: 720h)
