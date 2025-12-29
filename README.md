# REST API для управления задачами

Простое REST API приложение на Go для управления задачами, созданное с использованием стандартной библиотеки `net/http` и PostgreSQL.

## Описание

Это учебный проект, демонстрирующий создание REST API с нуля на языке Go. Проект включает:

-  Полный CRUD (Create, Read, Update, Delete) для задач
-  Работа с PostgreSQL через библиотеку sqlx
-  Использование стандартного пакета net/http
-  Docker Compose для локальной разработки
-  Подробные комментарии к каждой строке кода

## 🛠 Технологии

- **Go 1.24+** - язык программирования
- **PostgreSQL 15** - база данных
- **sqlx** - расширение для database/sql
- **Docker & Docker Compose** - контейнеризация

## 📁 Структура проекта

```
RestAPIFromZero/
├── cmd/
│   └── api/
│       └── main.go              # Точка входа в приложение
├── internal/
│   ├── database/
│   │   ├── database.go          # Подключение к БД
│   │   └── tasks.go             # Операции с задачами в БД
│   ├── handlers/
│   │   └── handlers.go          # HTTP обработчики
│   └── models/
│       └── task.go              # Модели данных
├── sql/
│   └── init.sql                 # SQL скрипт инициализации БД
├── docker-compose.yml           # Конфигурация Docker
├── go.mod                       # Зависимости Go
└── README.md                    # Документация
```

## 🚀 Быстрый старт

### Предварительные требования

- [Go 1.21+](https://golang.org/dl/)
- [Docker](https://www.docker.com/get-started) и [Docker Compose](https://docs.docker.com/compose/install/)

### Шаг 1: Клонирование репозитория

```bash
git clone <url-репозитория>
```

### Шаг 2: Запуск PostgreSQL

```bash
# Запускаем PostgreSQL в Docker контейнере
docker-compose up -d

# Проверяем, что контейнер запущен
docker-compose ps
```

### Шаг 3: Установка зависимостей Go

```bash
go mod download
```

### Шаг 4: Запуск приложения

```bash
go run cmd/api/main.go
```

Приложение запустится на `http://localhost:8080`

## 📡 API Endpoints

### 1. Получить все задачи

```bash
GET /tasks
```

**Пример запроса:**
```bash
curl http://localhost:8080/tasks
```

**Пример ответа:**
```json
[
  {
    "id": 1,
    "title": "Изучить Go",
    "description": "Пройти базовый курс по языку программирования Go",
    "completed": false,
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
]
```

### 2. Получить задачу по ID

```bash
GET /tasks/{id}
```

**Пример запроса:**
```bash
curl http://localhost:8080/tasks/1
```

**Пример ответа:**
```json
{
  "id": 1,
  "title": "Изучить Go",
  "description": "Пройти базовый курс по языку программирования Go",
  "completed": false,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

### 3. Создать новую задачу

```bash
POST /tasks/create
Content-Type: application/json
```

**Пример запроса:**
```bash
curl -X POST http://localhost:8080/tasks/create \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Написать REST API",
    "description": "Создать API для управления задачами",
    "completed": false
  }'
```

**Пример ответа:**
```json
{
  "id": 4,
  "title": "Написать REST API",
  "description": "Создать API для управления задачами",
  "completed": false,
  "created_at": "2024-01-15T11:00:00Z",
  "updated_at": "2024-01-15T11:00:00Z"
}
```

### 4. Обновить задачу

```bash
PUT /tasks/{id}
Content-Type: application/json
```

**Пример запроса:**
```bash
curl -X PUT http://localhost:8080/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Изучить Go",
    "completed": true
  }'
```

**Пример ответа:**
```json
{
  "id": 1,
  "title": "Изучить Go",
  "description": "Пройти базовый курс по языку программирования Go",
  "completed": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T11:15:00Z"
}
```

### 5. Удалить задачу

```bash
DELETE /tasks/{id}
```

**Пример запроса:**
```bash
curl -X DELETE http://localhost:8080/tasks/1
```

**Пример ответа:**
```json
{
  "message": "Задача с ID 1 успешно удалена"
}
```

## 🔧 Переменные окружения

Вы можете настроить приложение через переменные окружения:

- `DATABASE_URL` - строка подключения к PostgreSQL (по умолчанию: `postgres://taskuser:taskpass@localhost:5432/tasksdb?sslmode=disable`)
- `SERVER_PORT` - порт сервера (по умолчанию: `8080`)

## 🛑 Остановка приложения

```bash
# Остановить Go приложение - Ctrl+C в терминале

# Остановить PostgreSQL контейнер
docker-compose down

# Остановить и удалить все данные
docker-compose down -v
```

## 📚 Дополнительные команды

### Сборка бинарного файла

```bash
# Собрать приложение
go build -o bin/api cmd/api/main.go

# Запустить собранный файл
./bin/api
```

### Проверка кода

```bash
# Форматирование кода
go fmt ./...

# Проверка на ошибки
go vet ./...
```

## 📖 Изучение кода

Код содержит подробные комментарии к каждой строке. Рекомендуемый порядок изучения:

1. `internal/models/task.go` - модели данных
2. `sql/init.sql` - структура БД
3. `internal/database/database.go` - подключение к БД
4. `internal/database/tasks.go` - операции с БД
5. `internal/handlers/handlers.go` - HTTP обработчики
6. `cmd/api/main.go` - точка входа и роутинг
