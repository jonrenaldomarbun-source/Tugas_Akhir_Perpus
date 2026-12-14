package middleware

import (
	"net/http"
	"strings"

	"CMS/config"

	"github.com/gin-gonic/gin"
)

func isLocalDevOrigin(origin string) bool {
	return origin == "http://localhost" ||
		origin == "http://127.0.0.1" ||
		strings.HasPrefix(origin, "http://localhost:") ||
		strings.HasPrefix(origin, "http://127.0.0.1:")
}

// CORSMiddleware mengatur header Cross-Origin Resource Sharing berdasarkan konfigurasi .env
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		allowedOrigins := config.AppConfig.CORSAllowedOrigins
		isProd := config.AppConfig.AppEnv == "production"

		allowOrigin := ""
		for _, allowed := range allowedOrigins {
			if allowed == "*" {
				if isProd {
					if origin != "" && (origin == config.AppConfig.AppBaseURL || origin == config.AppConfig.FrontendURL) {
						allowOrigin = origin
					}
					continue
				}
				allowOrigin = "*"
				break
			}
			if origin != "" && allowed == origin {
				allowOrigin = origin
				break
			}
		}

		// Di mode development, izinkan port dinamis Flutter Web (localhost / 127.0.0.1) tanpa wildcard '*'
		if allowOrigin == "" && !isProd && isLocalDevOrigin(origin) {
			allowOrigin = origin
		}

		if allowOrigin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", allowOrigin)
		}
		if allowOrigin != "*" {
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			c.Writer.Header().Set("Vary", "Origin")
		}

		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, Accept, Origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, PATCH, DELETE")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

