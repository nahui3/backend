# Используем официальный образ Go
FROM golang:1.21-alpine AS builder

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем go.mod и go.sum (если есть)
COPY go.mod ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Финальный образ
FROM alpine:latest

# Устанавливаем ca-certificates и curl для healthcheck
RUN apk --no-cache add ca-certificates curl

WORKDIR /app

# Копируем бинарный файл из builder
COPY --from=builder /app/main .

# Создаем директорию для файлов
RUN mkdir -p /app/files/android /app/files/ios /app/files/web

# Открываем порт
EXPOSE 8080

# Запускаем приложение
CMD ["./main"]
