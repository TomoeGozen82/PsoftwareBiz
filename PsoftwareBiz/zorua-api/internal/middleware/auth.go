package middleware

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"zorua-api/internal/configuration"
)

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.Request.Header.Get("Authorization")
		if auth == "" {
			c.JSON(401, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		if auth != fmt.Sprintf("Bearer %s", configuration.Cfg.Server.Authorization) {
			c.JSON(401, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		c.Next()
	}
}
