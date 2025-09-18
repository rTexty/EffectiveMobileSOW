# Subscription Service

Простой REST-сервис для управления онлайн-подписками пользователей.

## Технологии

- Go 1.21
- Gin (веб-фреймворк)
- GORM (ORM)
- PostgreSQL
- Docker & Docker Compose
- Swagger

## API Эндпоинты

### Подписки
- `POST /api/v1/subscriptions` - Создание подписки
- `GET /api/v1/subscriptions` - Получение списка подписок
- `GET /api/v1/subscriptions/:id` - Получение подписки по ID
- `PUT /api/v1/subscriptions/:id` - Обновление подписки
- `DELETE /api/v1/subscriptions/:id` - Удаление подписки

### Расчет стоимости
- `GET /api/v1/subscriptions/cost` - Подсчет суммарной стоимости

## Запуск

### Docker Compose (рекомендуется)
1. Скопировать конфигурацию:
```bash
cp .env.example .env
```

2. Отредактировать `.env` под свои настройки

3. Запустить:
```bash
docker-compose up -d
```

### Локально
1. Установить PostgreSQL
2. Скопировать и настроить переменные окружения:
```bash
cp .env.example .env
# Отредактировать .env
```
3. Запустить:
```bash
go mod tidy
go run cmd/main.go
```

## Примеры запросов

### Создание подписки
```bash
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "1",
    "start_date": "07-2025"
  }'
```

### Получение списка подписок
```bash
curl "http://localhost:8080/api/v1/subscriptions?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&limit=10&offset=0"
```

### Расчет стоимости
```bash
curl "http://localhost:8080/api/v1/subscriptions/cost?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&start_date=07-2025&end_date=12-2025"
```

## Документация API

Swagger документация доступна в файле `docs/swagger.yaml`

## Конфигурация

Переменные окружения в `.env`:
- `DATABASE_URL` - строка подключения к PostgreSQL
- `PORT` - порт сервера (по умолчанию 8080)# EffectiveMobileSOW
