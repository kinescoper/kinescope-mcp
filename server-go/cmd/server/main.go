package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/kinescoper/kinescope-mcp/server-go/internal/server"
)

func main() {
	var (
		port       = flag.Int("port", 3000, "Server port")
		logLevel   = flag.String("log-level", "info", "Log level (debug, info, warn, error)")
		enableRateLimit = flag.Bool("enable-rate-limit", true, "Enable rate limiting")
		rateLimitMax = flag.Int("rate-limit-max", 100, "Maximum requests per window")
		allowedOrigins = flag.String("allowed-origins", "*", "Comma-separated list of allowed CORS origins")
	)
	flag.Parse()

	// Получить порт из env или флага
	portEnv := os.Getenv("PORT")
	if portEnv != "" {
		fmt.Sscanf(portEnv, "%d", port)
	}

	// Получить log level из env или флага
	if logLevelEnv := os.Getenv("LOG_LEVEL"); logLevelEnv != "" {
		*logLevel = logLevelEnv
	}

	// Создать конфигурацию сервера
	config := &server.Config{
		Port:            *port,
		LogLevel:        *logLevel,
		EnableRateLimit: *enableRateLimit,
		RateLimitMax:    *rateLimitMax,
		AllowedOrigins:  *allowedOrigins,
	}

	// Создать и запустить сервер
	srv := server.New(config)

	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := srv.Start(); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	<-sigChan
	log.Println("Shutting down server...")
	if err := srv.Shutdown(); err != nil {
		log.Fatalf("Error shutting down server: %v", err)
	}
	log.Println("Server stopped")
}
