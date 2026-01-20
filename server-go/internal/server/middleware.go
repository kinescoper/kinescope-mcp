package server

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// setupMiddleware настраивает middleware
func (s *Server) setupMiddleware() {
	// Request ID middleware
	s.router.Use(requestIDMiddleware(s.logger))

	// CORS middleware
	s.router.Use(corsMiddleware(s.config.AllowedOrigins))

	// Logging middleware
	s.router.Use(loggingMiddleware(s.logger))

	// Rate limiting (если включен)
	if s.config.EnableRateLimit {
		s.router.Use(rateLimitMiddleware(s.config.RateLimitMax, s.logger))
	}
}

// requestIDMiddleware добавляет Request ID к каждому запросу
func requestIDMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

// corsMiddleware настраивает CORS
func corsMiddleware(allowedOrigins string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		
		// Если разрешены все origins
		if allowedOrigins == "*" {
			c.Header("Access-Control-Allow-Origin", "*")
		} else {
			// Проверить, разрешен ли origin
			// TODO: Реализовать проверку списка origins
			c.Header("Access-Control-Allow-Origin", origin)
		}

		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID")
		c.Header("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// loggingMiddleware логирует запросы
func loggingMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		requestID, _ := c.Get("request_id")

		logger.Info("HTTP Request",
			zap.String("method", method),
			zap.String("path", path),
			zap.Int("status", status),
			zap.Duration("latency", latency),
			zap.String("request_id", requestID.(string)),
		)
	}
}

// rateLimitMiddleware ограничивает количество запросов
func rateLimitMiddleware(maxRequests int, logger *zap.Logger) gin.HandlerFunc {
	// Простая реализация rate limiting на основе IP
	// В production лучше использовать Redis или другой внешний store
	clients := make(map[string][]time.Time)
	window := 15 * time.Minute

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		// Очистить старые записи
		if times, exists := clients[ip]; exists {
			validTimes := []time.Time{}
			for _, t := range times {
				if now.Sub(t) < window {
					validTimes = append(validTimes, t)
				}
			}
			clients[ip] = validTimes
		}

		// Проверить лимит
		if len(clients[ip]) >= maxRequests {
			logger.Warn("Rate limit exceeded",
				zap.String("ip", ip),
				zap.String("request_id", c.GetString("request_id")),
			)
			c.JSON(http.StatusTooManyRequests, gin.H{
				"jsonrpc": "2.0",
				"error": gin.H{
					"code":    -32000,
					"message": "Too many requests, please try again later",
				},
			})
			c.Abort()
			return
		}

		// Добавить текущий запрос
		clients[ip] = append(clients[ip], now)
		c.Next()
	}
}
