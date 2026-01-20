package server

// Config содержит конфигурацию сервера
type Config struct {
	Port            int
	LogLevel        string
	EnableRateLimit bool
	RateLimitMax    int
	AllowedOrigins  string
}
