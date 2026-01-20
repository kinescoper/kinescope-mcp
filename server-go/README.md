# Kinescope MCP Server (Go Implementation)

Go версия MCP сервера для Kinescope API.

## 🚀 Особенности

- ✅ **Высокая производительность** - Go обеспечивает отличную производительность
- ✅ **Низкое потребление памяти** - эффективное использование ресурсов
- ✅ **Простое развертывание** - один бинарный файл
- ✅ **Per-request authentication** - API ключ передается в заголовке Authorization
- ✅ **Production-ready** - health checks, logging, rate limiting

## 📋 Требования

- Go 1.21 или выше
- Docker (опционально, для контейнеризации)

## 🔨 Сборка

```bash
# Собрать бинарный файл
go build -o kinescope-mcp-server ./cmd/server

# Или с флагами для production
go build -ldflags="-s -w" -o kinescope-mcp-server ./cmd/server
```

## 🚀 Запуск

```bash
# Базовый запуск
./kinescope-mcp-server

# С опциями
./kinescope-mcp-server --port 3000 --log-level info
```

## 📦 Docker

```bash
# Собрать образ
docker build -t kinescope-mcp-server:latest .

# Запустить
docker run -d -p 3000:3000 kinescope-mcp-server:latest
```

## ⚙️ Конфигурация

Сервер использует переменные окружения:

```bash
PORT=3000
LOG_LEVEL=info
ENABLE_RATE_LIMIT=true
RATE_LIMIT_MAX=100
ALLOWED_ORIGINS=*
```

**Примечание:** API ключ Kinescope НЕ требуется в конфигурации - он передается клиентом в заголовке `Authorization`.

## 📚 Документация

- [API Documentation](./docs/API.md)
- [Deployment Guide](./docs/DEPLOYMENT.md)
- [Configuration](./docs/CONFIGURATION.md)
