# Развертывание Go версии MCP сервера

## 🚀 Быстрое развертывание

### Вариант 1: Docker (рекомендуется)

```bash
# Клонировать репозиторий
git clone https://github.com/kinescoper/kinescope-mcp.git
cd kinescope-mcp/server-go

# Собрать и запустить
docker compose up -d --build

# Проверить
curl http://localhost:3000/health
```

### Вариант 2: Прямой запуск

```bash
# Собрать бинарный файл
go build -ldflags="-s -w" -o kinescope-mcp-server ./cmd/server

# Запустить
./kinescope-mcp-server --port 3000
```

## 📋 Команды для VPS

```bash
# 1. Клонировать репозиторий
git clone https://github.com/kinescoper/kinescope-mcp.git
cd kinescope-mcp/server-go

# 2. Собрать Docker образ
docker build -t kinescope-mcp-server:latest .

# 3. Запустить контейнер
docker run -d \
  --name kinescope-mcp-server \
  -p 3000:3000 \
  -e PORT=3000 \
  -e LOG_LEVEL=info \
  kinescope-mcp-server:latest

# 4. Проверить
curl http://localhost:3000/health
```

## ⚙️ Переменные окружения

```bash
PORT=3000                    # Порт сервера
LOG_LEVEL=info              # Уровень логирования (debug, info, warn, error)
ENABLE_RATE_LIMIT=true      # Включить rate limiting
RATE_LIMIT_MAX=100          # Максимум запросов в окне
ALLOWED_ORIGINS=*           # Разрешенные CORS origins
```

## 🔍 Проверка

```bash
# Health check
curl http://localhost:3000/health

# Readiness check
curl http://localhost:3000/ready

# Логи
docker logs kinescope-mcp-server
```

## 📦 Преимущества Go версии

- ✅ **Высокая производительность** - Go обеспечивает отличную производительность
- ✅ **Низкое потребление памяти** - эффективное использование ресурсов
- ✅ **Один бинарный файл** - простое развертывание
- ✅ **Быстрый старт** - нет необходимости в Node.js runtime
