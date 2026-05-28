package middleware

import (
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type LoggerConfig struct {
	Output    string
	MaxSize   int
	MaxBackups int
	MaxAge     int
	Compress  bool
}

func NewLoggerConfig() *LoggerConfig {
	return &LoggerConfig{
		Output:    "logs/app.log",
		MaxSize:  100,
		MaxBackups: 30,
		MaxAge:    90,
		Compress:  true,
	}
}

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery
		method := c.Request.Method

		requestID := uuid.New().String()
		c.Set("request_id", requestID)

		c.Next()

		latency := time.Since(start)

		clientIP := c.ClientIP()
		userAgent := c.Request.UserAgent()

		if query != "" {
			path = path + "?" + query
		}

		os.Stdout.Write([]byte(time.Now().Format("2006/01/02 - 15:04:05") + " | " + requestID + " | " + method + " | " + path + " | " + clientIP + " | " + userAgent + " | " + latency.String() + " | " + "\n"))
	}
}