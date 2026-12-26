package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/go-wallets/internal/auth"
	customError "github.com/yourusername/go-wallets/internal/errors"

)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		token := c.GetHeader("Authorization")
		if token == "" {
			c.Error(customError.NewAppError(http.StatusUnauthorized, "NO_TOKEN", "no token provided"))
			c.Abort()
			return
		}

		parts := strings.Split(token, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.Error(customError.NewAppError(http.StatusUnauthorized, "INVALID_TOKEN", "invalid token format"))
			c.Abort()
			return
		}

		tokenString := parts[1]
		claims, err := auth.VerifyToken(tokenString)
		if err != nil {
			c.Error(err)
			c.Abort()
			return
		}

		c.Set("user_id", claims)
		c.Set("email", claims.Email)
		
		c.Next()
	}
}
