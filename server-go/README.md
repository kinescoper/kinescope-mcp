# Kinescope MCP Server (Go Implementation)

Go версия MCP сервера для Kinescope API.

## 🚀 Особенности

- ✅ **Высокая производительность** - Go обеспечивает отличную производительность
- ✅ **Низкое потребление памяти** - эффективное использование ресурсов
- ✅ **Простое развертывание** - один бинарный файл
- ✅ **Per-request authentication** - API ключ передается в заголовке Authorization
- ✅ **Production-ready** - health checks, logging, rate limiting

## ⚠️ Статус

**Базовая версия** - HTTP сервер работает, но MCP протокол еще не полностью реализован.

См. [TODO.md](./TODO.md) для списка задач.

## 📋 Требования

- Go 1.21 или выше
- Docker (опционально, для контейнеризации)

## 🔨 Сборка

```bash
# Собрать бинарный файл
go build -o kinescope-mcp-server ./cmd/server

# Или с флагами для production
go build -ldflags="-s -w" -o kinescope-mcp-server ./cmd/server

# Или через Makefile
make build
```

## 🚀 Запуск

```bash
# Базовый запуск
./kinescope-mcp-server

# С опциями
./kinescope-mcp-server --port 3000 --log-level info

# Или через Makefile
make run
```

## 📦 Docker

```bash
# Собрать образ
docker build -t kinescope-mcp-server:latest .

# Запустить
docker run -d -p 3000:3000 kinescope-mcp-server:latest

# Или через docker-compose
docker compose up -d
```

## ⚙️ Конфигурация

Сервер использует переменные окружения или флаги командной строки:

```bash
PORT=3000                    # Порт сервера
LOG_LEVEL=info              # Уровень логирования (debug, info, warn, error)
ENABLE_RATE_LIMIT=true      # Включить rate limiting
RATE_LIMIT_MAX=100          # Максимум запросов в окне
ALLOWED_ORIGINS=*           # Разрешенные CORS origins
```

**Примечание:** API ключ Kinescope НЕ требуется в конфигурации - он передается клиентом в заголовке `Authorization`.

## 📚 Документация

- [Deployment Guide](./DEPLOY.md) - Развертывание на VPS
- [TODO](./TODO.md) - Список задач и статус реализации
- [Main README](../README.md) - Основная документация проекта

## 🏗️ Архитектура

```
cmd/server/
  └── main.go          # Точка входа

internal/server/
  ├── config.go        # Конфигурация
  ├── server.go        # Основной сервер
  ├── routes.go        # Маршруты
  ├── middleware.go    # Middleware (CORS, logging, rate limiting)
  └── logger.go        # Логирование
```

## 🔍 Проверка работы

```bash
# Health check
curl http://localhost:3000/health

# Readiness check
curl http://localhost:3000/ready
```

## 📝 Пример конфигурации клиента

```json
{
  "mcpServers": {
    "Kinescope MCP": {
      "type": "streamable-http",
      "url": "https://mcp.yourdomain.com",
      "headers": {
        "Authorization": "your_kinescope_api_key_here"
      }
    }
  }
}
```

## 🆘 Troubleshooting

### Проблема: Порт занят

```bash
# Найти процесс
sudo lsof -i :3000

# Или изменить порт
./kinescope-mcp-server --port 8080
```

### Проблема: Ошибка компиляции

```bash
# Обновить зависимости
go mod tidy
go mod download
```

## 📦 Преимущества Go версии

- **Производительность** - Go компилируется в нативный код
- **Память** - Низкое потребление памяти
- **Развертывание** - Один бинарный файл, не нужен runtime
- **Быстрый старт** - Нет необходимости в Node.js

## 🔄 Сравнение с TypeScript версией

| Характеристика | TypeScript | Go |
|----------------|------------|-----|
| Производительность | Хорошая | Отличная |
| Память | Средняя | Низкая |
| Размер образа | ~200MB | ~20MB |
| Время старта | Среднее | Быстрое |
| MCP протокол | ✅ Полностью | 🚧 В процессе |

## 📚 Дополнительные ресурсы

- [MCP Specification](https://modelcontextprotocol.io/)
- [Official Go SDK](https://github.com/modelcontextprotocol/go-sdk)
- [Gin Framework](https://gin-gonic.com/)
