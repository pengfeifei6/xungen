package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/local/pdd-detection-backend/internal/auth"
	"github.com/local/pdd-detection-backend/internal/response"
)

const UserIDKey = "user_id"

func Auth(tokens *auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		claims, err := tokens.Verify(strings.TrimSpace(parts[1]))
		if err != nil {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		c.Set(UserIDKey, claims.UserID)
		c.Next()
	}
}

func UserID(c *gin.Context) uint64 {
	value, ok := c.Get(UserIDKey)
	if !ok {
		return 0
	}
	id, _ := value.(uint64)
	return id
}
