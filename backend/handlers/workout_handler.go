package handlers

import (
	"REC_CODERS/backend/services"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type WorkoutHandler struct {
	service services.WorkoutServiceInterface
}

func NewWorkoutHandler(service services.WorkoutServiceInterface) *WorkoutHandler {
	return &WorkoutHandler{
		service: service,
	}
}

// 📌 GET /workouts/mine
func (handler *WorkoutHandler) GetWorkoutsByUser(c *gin.Context) {
	// Obtener userID desde el token (guardado en el contexto por el middleware)
	userIDStr, ok := c.Get("user_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	uid, err := primitive.ObjectIDFromHex(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ID de usuario inválido"})
		return
	}

	workouts, err := handler.service.GetWorkoutsByUser(uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, workouts)
}
