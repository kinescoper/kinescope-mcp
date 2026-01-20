package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Server представляет MCP сервер
type Server struct {
	config     *Config
	httpServer *http.Server
	logger     *zap.Logger
	router     *gin.Engine
}

// New создает новый экземпляр сервера
func New(config *Config) *Server {
	// Настроить логирование
	logger := initLogger(config.LogLevel)

	// Настроить Gin
	if config.LogLevel == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())

	// Создать сервер
	srv := &Server{
		config: config,
		logger: logger,
		router: router,
	}

	// Настроить middleware и routes
	srv.setupMiddleware()
	srv.setupRoutes()

	// Создать HTTP сервер
	srv.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", config.Port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	return srv
}

// Start запускает сервер
func (s *Server) Start() error {
	s.logger.Info("Starting Kinescope MCP Server",
		zap.Int("port", s.config.Port),
		zap.String("log_level", s.config.LogLevel),
	)

	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start server: %w", err)
	}
	return nil
}

// Shutdown останавливает сервер gracefully
func (s *Server) Shutdown() error {
	s.logger.Info("Shutting down server...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("error shutting down server: %w", err)
	}

	s.logger.Info("Server stopped")
	return nil
}
