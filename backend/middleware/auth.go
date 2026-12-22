package middleware

import (
	"net/http"
	"strings"

	"REC_CODERS/backend/auth"
	"REC_CODERS/backend/repositories"

	"github.com/gin-gonic/gin"
)

// AuthMiddlewareWithSession recibe el repositorio de sesiones
func AuthMiddlewareWithSession(sessionRepo repositories.SessionRepositoryInterface, userRepo repositories.UserRepositoryInterface) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token de autorización requerido"})
			c.Abort()
			return
		}

		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Formato de token inválido"})
			c.Abort()
			return
		}

		tokenString := tokenParts[1]

		claims, err := auth.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token inválido"})
			c.Abort()
			return
		}

		if _, err := sessionRepo.ObtenerSesionPorToken(tokenString); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Sesión inválida o cerrada"})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)

		// ⚡ Inyectar rol del usuario
		user, err := userRepo.ObtenerUsuarioPorID(claims.UserID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no encontrado"})
			c.Abort()
			return
		}
		c.Set("user_rol", user.Rol)

		c.Next()
	}
}
