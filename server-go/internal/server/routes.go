package server

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// setupRoutes настраивает маршруты
func (s *Server) setupRoutes() {
	// Health check endpoints
	s.router.GET("/health", s.healthCheck)
	s.router.GET("/ready", s.readinessCheck)

	// MCP endpoint
	s.router.POST("/", s.handleMCPRequest)
	s.router.GET("/", s.handleRoot)
}

// healthCheck возвращает статус здоровья сервера
func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"version":   "0.1.0-go",
		"uptime":    time.Since(startTime).Seconds(),
	})
}

// readinessCheck проверяет готовность сервера
func (s *Server) readinessCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"ready":     true,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"message":   "Server is ready. API key should be provided in Authorization header per request.",
	})
}

// handleMCPRequest обрабатывает MCP запросы
func (s *Server) handleMCPRequest(c *gin.Context) {
	// Извлечь API ключ из заголовка Authorization
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"jsonrpc": "2.0",
			"error": gin.H{
				"code":    -32001,
				"message": "Authorization header is required. Provide your Kinescope API key in Authorization header.",
			},
		})
		return
	}

	// Извлечь токен (убрать "Bearer " если есть)
	apiKey := authHeader
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		apiKey = authHeader[7:]
	}

	// TODO: Реализовать обработку MCP протокола
	// Пока возвращаем заглушку
	c.JSON(http.StatusOK, gin.H{
		"jsonrpc": "2.0",
		"id":      nil,
		"result": gin.H{
			"message": "MCP request received",
			"api_key_provided": len(apiKey) > 0,
		},
	})
}

// handleRoot обрабатывает GET запросы к корню
func (s *Server) handleRoot(c *gin.Context) {
	// Если это запрос из браузера, перенаправить
	if c.GetHeader("Sec-Fetch-Dest") == "document" {
		c.Redirect(http.StatusMovedPermanently, "https://kinescope.io")
		return
	}

	c.JSON(http.StatusMethodNotAllowed, gin.H{
		"jsonrpc": "2.0",
		"error": gin.H{
			"code":    -32000,
			"message": "Method not supported",
		},
	})
}

var startTime = time.Now()
