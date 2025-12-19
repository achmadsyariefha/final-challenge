package middlewares

import (
	"final-challenge/dto"
	"final-challenge/helpers"
	"maps"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, dto.BaseResponseError{
			Success: false,
			Message: "Unauthorized",
		})
		c.Abort()
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	claims, err := helpers.VerifyToken(tokenString)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.BaseResponseError{
			Success: false,
			Message: "Invalid token",
		})
		c.Abort()
		return
	}

	userData := map[string]any{}
	maps.Copy(userData, claims)
	c.Set("userData", userData)
	c.Next()
}