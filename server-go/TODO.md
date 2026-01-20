# TODO: Go версия MCP сервера

## ✅ Реализовано

- [x] Базовая структура проекта
- [x] HTTP сервер на Gin
- [x] Health checks (`/health`, `/ready`)
- [x] Structured logging (zap)
- [x] Request ID middleware
- [x] CORS middleware
- [x] Rate limiting middleware
- [x] Извлечение API ключа из заголовка Authorization
- [x] Docker контейнеризация
- [x] Graceful shutdown

## 🚧 В процессе / TODO

### Критично

- [ ] Реализовать MCP протокол (JSON-RPC 2.0)
  - [ ] Обработка `initialize` запроса
  - [ ] Обработка `tools/list` запроса
  - [ ] Обработка `tools/call` запроса
  - [ ] Поддержка streamable HTTP транспорта

- [ ] Интеграция с Kinescope API
  - [ ] HTTP клиент для Kinescope API
  - [ ] Обработка всех endpoints
  - [ ] Обработка ошибок API

- [ ] Динамические инструменты
  - [ ] `kinescope_list_api_endpoints`
  - [ ] `kinescope_get_api_endpoint_schema`
  - [ ] `kinescope_invoke_api_endpoint`

### Важно

- [ ] Статические инструменты (126+ endpoints)
- [ ] Фильтрация по ресурсам
- [ ] Client compatibility layer
- [ ] Валидация запросов (Zod схемы → Go структуры)

### Опционально

- [ ] Метрики (Prometheus)
- [ ] Distributed tracing
- [ ] Кэширование (Redis)
- [ ] Улучшенный rate limiting (Redis-based)

## 📚 Ресурсы

- [MCP Specification](https://modelcontextprotocol.io/)
- [Official Go SDK](https://github.com/modelcontextprotocol/go-sdk)
- [JSON-RPC 2.0 Specification](https://www.jsonrpc.org/specification)

## 🔧 Текущий статус

Базовая версия сервера работает и отвечает на health checks. 
MCP протокол пока не реализован - это следующий шаг.

Для полной функциональности нужно:
1. Интегрировать MCP Go SDK или реализовать протокол вручную
2. Добавить клиент для Kinescope API
3. Реализовать обработку всех MCP методов
