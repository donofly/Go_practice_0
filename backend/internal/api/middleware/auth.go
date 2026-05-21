package middleware

import (
	"strings"

	"strategy-backend/internal/pkg/jwt"
	"strategy-backend/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware 攔截未授權的請求
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 從 HTTP Header 獲取 Authorization 欄位
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, 401, "UNAUTHORIZED", "Authorization header is required")
			return
		}

		// 2. 標準格式應為: "Bearer <token>"，進行切開驗證
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			response.Error(c, 401, "UNAUTHORIZED", "Authorization header format must be Bearer {token}")
			return
		}

		tokenString := parts[1]

		// 3. 解析並驗證 Token 
		userID, err := jwt.ParseToken(tokenString, jwtSecret)
		if err != nil {
			if err == jwt.ErrExpiredToken {
				response.Error(c, 401, "UNAUTHORIZED", "Token has expired")
				return
			}
			response.Error(c, 401, "UNAUTHORIZED", "Invalid token")
			return
		}

		// 4. 將解析出來的 userid 塞進 Gin 的Context
		c.Set("current_user_id", userID)

		c.Next()
	}
}