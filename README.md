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

```bash
cd ..
docker-compose up backend
```

### Локально

```bash
# Установка зависимостей
go mod download

# Запуск сервера
go run main.go
```

Сервер запустится на порту 8080 (или из переменной окружения `PORT`).

## Переменные окружения

- `PORT` - Порт для запуска сервера (по умолчанию: 8080)

## Структура файлов

Файлы должны находиться в директории `/app/files` со следующей структурой:

```
/app/files/
├── android/     # Файлы для Android
├── ios/         # Файлы для iOS
└── web/         # Файлы для Web
```

## Разработка

### Зависимости

- `github.com/gorilla/mux` - HTTP роутер
- `github.com/rs/cors` - CORS middleware

### Сборка

```bash
go build -o main .
```

### Тестирование

```bash
# Проверка health endpoint
curl http://localhost:8080/health

# Получение списка файлов
curl http://localhost:8080/api/v1/files

# Получение файлов для платформы
curl http://localhost:8080/api/v1/files/android

# Скачивание файла
curl http://localhost:8080/api/v1/files/android/interface.json -o interface.json
```
