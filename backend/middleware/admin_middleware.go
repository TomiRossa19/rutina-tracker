package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CheckAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("user_rol")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "No se encontró el rol del usuario"})
			c.Abort()
			return
		}

		if role != "Admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Acceso restringido: se requiere rol de administrador"})
			c.Abort()
			return
		}

		c.Next()
	}
}
