# Task Service

Сервис для управления задачами с HTTP API на Go.

## Требования

- Go `1.23+`
- Docker и Docker Compose

## Быстрый запуск через Docker Compose

```bash
docker compose up --build
```

После запуска сервис будет доступен по адресу `http://localhost:8080`.

Если `postgres` уже запускался ранее со старой схемой, пересоздай volume:

```bash
docker compose down -v
docker compose up --build
```

Причина в том, что SQL-файлы из папки `migrations` монтируются в `docker-entrypoint-initdb.d` и применяются только при инициализации пустого data volume.

## Swagger

Swagger UI:

```text
http://localhost:8080/swagger/
```

OpenAPI JSON:

```text
http://localhost:8080/swagger/openapi.json
```

## API

Базовый префикс API:

```text
/api/v1
```

Основные маршруты:

- `POST /api/v1/tasks`
- `GET /api/v1/tasks`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`

## Периодичность задач

Добавил поле `scheduled_at` и объект `recurrence` при создании задачи.

Поддерживаемые типы периодичности:

- `daily` - каждый `interval_days` день (по умолчанию 1)
- `monthly_day` - каждый месяц в указанное число (`day_of_month` от 1 до 30)
- `specific_dates` - только в конкретные даты (массив `dates` в формате `YYYY-MM-DD`)
- `even_days` / `odd_days` - только четные или нечетные дни месяца

Пример как создать ежедневную задачу:

```json
{
  "title": "Обзвон пациентов",
  "description": "Список из CRM",
  "scheduled_at": "2026-04-07T10:00:00Z",
  "recurrence": {
    "type": "daily",
    "interval_days": 1
  }
}
```

### Небольшие допущения

- `scheduled_at` можно не передавать - тогда берем текущее время.
- Для `monthly_day` день в `scheduled_at` должен совпадать с `day_of_month`.
- Для `even_days` / `odd_days` день в `scheduled_at` должен совпадать с типом.
- Для `specific_dates` дата из `scheduled_at` автоматически добавляется в список, если её там нет.
- При создании периодической задачи материализуются задачи на 90 дней вперед.
- Обновление периодичности в `PUT /tasks/{id}` пока не делал, чтобы не ломать уже созданные задачи, логику можно вынести в отдельный endpoint.
- OpenAPI/Swagger не обновлял - при необходимости можно перегенерировать.
