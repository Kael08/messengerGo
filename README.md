# MessengerGo API

Простое REST API для работы с чатами и сообщениями, написанное на Go. Можно создавать чаты, отправлять сообщения и получать историю переписки.

## Что это за проект?

Это тестовое задание - REST API для мессенджера. Реализованы базовые операции с чатами и сообщениями: создание, получение, удаление. При удалении чата все сообщения удаляются автоматически (каскадное удаление).

## Технологии

- **Go 1.21+** - основной язык
- **GORM** - для работы с базой данных
- **PostgreSQL** - база данных
- **Gorilla Mux** - роутинг HTTP запросов
- **Docker** - для контейнеризации
- **Goose** - миграции БД (файлы миграций есть, можно запускать вручную или использовать AutoMigrate)

## Структура проекта

Проект разбит на несколько пакетов для удобства:

```
messengerGo/
├── models/          # Модели данных (Chat, Message)
├── handlers/        # HTTP обработчики запросов
├── database/        # Настройка подключения к БД
├── migrations/      # SQL миграции для goose
├── main.go          # Точка входа приложения
├── Dockerfile       # Образ для Docker
└── docker-compose.yml # Настройка Docker Compose
```

## Как запустить?

Самый простой способ - через Docker Compose:

```bash
docker-compose up --build
```

Эта команда запустит PostgreSQL и само приложение. API будет доступно на `http://localhost:8080`.

Чтобы остановить:

```bash
docker-compose down
```

Если нужно также удалить данные из базы:

```bash
docker-compose down -v
```

## API Endpoints

### POST /chats/

Создает новый чат.

**Запрос:**
```json
{
  "title": "Название чата"
}
```

**Ответ:** `201 Created`
```json
{
  "id": 1,
  "title": "Название чата",
  "created_at": "2024-01-01T00:00:00Z"
}
```

### POST /chats/{id}/messages/

Отправляет сообщение в чат.

**Запрос:**
```json
{
  "text": "Текст сообщения"
}
```

**Ответ:** `201 Created`
```json
{
  "id": 1,
  "chat_id": 1,
  "text": "Текст сообщения",
  "created_at": "2024-01-01T00:00:00Z"
}
```

### GET /chats/{id}

Получает чат и последние N сообщений.

**Query параметры:**
- `limit` (необязательный) - сколько сообщений вернуть. По умолчанию 20, максимум 100.

**Пример:** `GET /chats/1?limit=20`

**Ответ:** `200 OK`
```json
{
  "id": 1,
  "title": "Название чата",
  "created_at": "2024-01-01T00:00:00Z",
  "messages": [
    {
      "id": 1,
      "chat_id": 1,
      "text": "Текст сообщения",
      "created_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

Сообщения возвращаются отсортированными по `created_at` (от старых к новым).

### DELETE /chats/{id}

Удаляет чат. Все сообщения из этого чата удаляются автоматически.

**Ответ:** `204 No Content`

## Валидация

- **title**: обязательное поле, от 1 до 200 символов. Пробелы по краям автоматически удаляются.
- **text**: обязательное поле, от 1 до 5000 символов. Пробелы по краям автоматически удаляются.

Если отправить сообщение в несуществующий чат, вернется `404 Not Found`.

## Тесты

Тесты написаны с использованием `httptest` и `testify`. Чтобы запустить:

```bash
go test ./handlers/...
```

Для тестов нужна PostgreSQL на localhost с пользователем postgres/postgres и базой `messenger_test`.

## Миграции

Миграции выполняются автоматически при старте приложения через GORM AutoMigrate. 

Также есть файлы миграций для goose в папке `migrations/`. Если хотите запустить их вручную:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
goose -dir migrations postgres "host=localhost user=postgres password=postgres dbname=messenger sslmode=disable" up
```

## Локальная разработка (без Docker)

Если хочется запускать без Docker:

1. Установите зависимости:
```bash
go mod download
```

2. Запустите PostgreSQL локально

3. Установите переменную окружения:
```bash
# Linux/Mac
export DATABASE_URL="host=localhost user=postgres password=postgres dbname=messenger sslmode=disable"

# Windows (PowerShell)
$env:DATABASE_URL="host=localhost user=postgres password=postgres dbname=messenger sslmode=disable"
```

4. Запустите приложение:
```bash
go run main.go
```

## Особенности реализации

- Каскадное удаление настроено и на уровне БД (`ON DELETE CASCADE` в миграциях), и на уровне GORM
- Валидация длины строк учитывает Unicode символы (используется `utf8.RuneCountInString`), чтобы корректно работать с кириллицей
- Все запросы логируются через middleware
- Проект структурирован: обработчики отдельно от моделей, логика отделена от работы с БД
