# Backend API - NAHUI3

REST API сервис на Go для предоставления файлов интерфейсов клиентским приложениям (Android, iOS, Web).

## Описание

Сервис предоставляет REST API для получения файлов интерфейсов, загруженных через админ-панель. Файлы организованы по платформам: `android`, `ios`, `web`.

## API Endpoints

### Health Check
```
GET /health
```
Проверка работоспособности сервиса.

### Получить список всех файлов
```
GET /api/v1/files
```

### Получить файлы для платформы
```
GET /api/v1/files/{platform}
```
Где `{platform}` может быть: `android`, `ios`, `web`

### Скачать файл
```
GET /api/v1/files/{platform}/{filename}
```

## Запуск

### Через Docker Compose (рекомендуется)

Из папки **backend** запускаются оба сервиса: backend и админ-панель. Админка подтягивается из репозитория [nahui3/admin](https://github.com/nahui3/admin) при сборке образа (локально клонировать не нужно).

```bash
cd backend
docker compose up -d
```

- **Backend API**: http://localhost:8080  
- **Админ-панель**: http://localhost:8000/admin/

Файлы интерфейсов и данные админки хранятся в папке `backend/`:
- `files/` — общая директория файлов (android, ios, web)
- `data/` — база SQLite и медиа админки (создаётся при первом запуске)

Создание суперпользователя:
```bash
docker compose exec admin python manage.py createsuperuser
```

### Локально (только backend)

```bash
go mod download
go run main.go
```

Сервер запустится на порту 8080 (или из переменной окружения `PORT`). Директория `files/` с подпапками `android/`, `ios/`, `web/` должна существовать.

## Переменные окружения

- `PORT` — порт сервера (по умолчанию: 8080)

## Структура файлов

Файлы должны находиться в директории `files/` (внутри backend):

```
backend/files/
├── android/
├── ios/
└── web/
```

## Разработка

### Зависимости

- `github.com/gorilla/mux` — HTTP роутер
- `github.com/rs/cors` — CORS middleware

### Сборка и тесты

```bash
go build -o main .
curl http://localhost:8080/health
curl http://localhost:8080/api/v1/files
```
