# Multi-stage build для оптимизации размера образа
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Копируем go mod файлы
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем бинарный файл
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o kinescope-mcp-server ./cmd/server

# Production образ
FROM alpine:latest

WORKDIR /app

# Установить ca-certificates для HTTPS запросов
RUN apk --no-cache add ca-certificates

# Создать non-root пользователь
RUN addgroup -g 1001 -S appuser && \
    adduser -S appuser -u 1001

# Копировать бинарный файл из builder
COPY --from=builder --chown=appuser:appuser /app/kinescope-mcp-server .

# Переключиться на non-root пользователь
USER appuser

# Открыть порт
EXPOSE 3000

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --quiet --tries=1 --spider http://localhost:3000/health || exit 1

# Переменные окружения по умолчанию
ENV PORT=3000
ENV LOG_LEVEL=info

# Запустить сервер
CMD ["./kinescope-mcp-server"]
