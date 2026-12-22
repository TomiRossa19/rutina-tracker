package handlers

import (
	"REC_CODERS/backend/dto"
	"REC_CODERS/backend/services"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RoutineHandler struct {
	service services.RoutineServiceInterface
}

func NewRoutineHandler(service services.RoutineServiceInterface) *RoutineHandler {
	return &RoutineHandler{
		service: service,
	}
}

// 📌 POST /routines
func (handler *RoutineHandler) CreateRoutine(c *gin.Context) {
	var request dto.RoutineRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Obtener userID desde el contexto (JWT)
	userIDStr, ok := c.Get("user_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	uid, err := primitive.ObjectIDFromHex(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Formato de userID inválido"})
		return
	}

	routine, err := handler.service.CreateRoutine(uid, request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, routine)
}

// 📌 PUT /routines/:id
func (handler *RoutineHandler) UpdateRoutine(c *gin.Context) {
	id := c.Param("id")

	var request dto.RoutineRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Obtener userID desde el contexto (JWT)
	userIDStr, ok := c.Get("user_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	uidHex, ok := userIDStr.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al leer el userID"})
		return
	}

	uid, err := primitive.ObjectIDFromHex(uidHex)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ID de usuario inválido"})
		return
	}

	routine, err := handler.service.UpdateRoutine(uid, id, request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, routine)
}

// 📌 DELETE /routines/:id
func (handler *RoutineHandler) DeleteRoutine(c *gin.Context) {
	id := c.Param("id")

	// Obtener userID desde el contexto (JWT)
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

	err = handler.service.DeleteRoutine(uid, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Rutina eliminada correctamente"})
}

// 📌 POST /workouts/:routineID/done
func (handler *RoutineHandler) MarkRoutineAsDone(c *gin.Context) {
	routineID := c.Param("routineID")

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

	routine, err := handler.service.MarkRoutineAsDone(uid, routineID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, routine)
}

// 📌 GET /routines/mine
func (handler *RoutineHandler) GetUserRoutines(c *gin.Context) {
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

	routines, err := handler.service.GetRoutinesByUser(uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, routines)
}

// 📌 GET /user/routines/:id
func (handler *RoutineHandler) GetRoutineByID(c *gin.Context) {
	routineID := c.Param("id")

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

	routine, err := handler.service.GetRoutineByID(uid, routineID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, routine)
}
