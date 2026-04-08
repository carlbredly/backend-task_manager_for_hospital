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

Причина в том, что SQL-файл из `migrations/0001_create_tasks.up.sql` монтируется в `docker-entrypoint-initdb.d` и применяется только при инициализации пустого data volume.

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

Для `POST /api/v1/tasks` и `PUT /api/v1/tasks/{id}` поддерживается объект `recurrence`:

```json
{
  "type": "daily",
  "every_days": 2
}
```

Поддерживаемые типы:

- `daily` — каждый `n`-й день (`every_days > 0`)
- `monthly` — в конкретный день месяца (`day_of_month` от 1 до 30)
- `specific_dates` — только на указанные даты (`dates` в формате `YYYY-MM-DD`)
- `even_days` / `odd_days` — только на четные/нечетные дни месяца
- `none` — без периодичности (поведение по умолчанию)

Фильтрация задач по дате:

```text
GET /api/v1/tasks?date=YYYY-MM-DD
```

Если `date` передан, сервис возвращает только задачи, которые должны быть активны в указанную дату с учетом настроек периодичности.

## Принятые предположения

- Периодичность хранится на самой задаче и не создает отдельные дочерние сущности в БД.
- Для `daily` отсчет ведется от `created_at` задачи (UTC).
- Задача без `recurrence` считается задачей без ограничений периодичности и включается в выдачу.
