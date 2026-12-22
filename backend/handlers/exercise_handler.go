package handlers

import (
	"REC_CODERS/backend/dto"
	"REC_CODERS/backend/services"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ExerciseHandler struct {
	service services.ExerciseServiceInterface
}

func NewExerciseHandler(service services.ExerciseServiceInterface) *ExerciseHandler {
	return &ExerciseHandler{
		service: service,
	}
}

func (handler *ExerciseHandler) CreateExercise(c *gin.Context) {
	var request dto.ExerciseRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Obtener el ID del usuario desde el contexto
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no se encontró el ID del usuario"})
		return
	}

	// Convertir el ID a string (por si no lo es)
	idUsuario := fmt.Sprintf("%v", userID)

	// Crear el ejercicio pasando el ID del usuario
	exercise, err := handler.service.CreateExercise(request, idUsuario)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, exercise)
}

func (handler *ExerciseHandler) GetExerciseByID(c *gin.Context) {
	id := c.Param("id")

	exercise, err := handler.service.GetExerciseByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, exercise)
}

func (handler *ExerciseHandler) UpdateExercise(c *gin.Context) {
	id := c.Param("id")

	var request dto.ExerciseRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	exercise, err := handler.service.UpdateExercise(id, request)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, exercise)
}

func (handler *ExerciseHandler) DeleteExercise(c *gin.Context) {
	id := c.Param("id")

	err := handler.service.DeleteExercise(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ejercicio eliminado correctamente"})
}

func (handler *ExerciseHandler) SearchExercises(c *gin.Context) {
	var search dto.SearchExerciseRequest

	search.Nombre = c.Query("nombre")
	search.Categoria = c.Query("categoria")
	search.GrupoMuscular = c.Query("grupoMuscular")

	exercises, err := handler.service.SearchExercises(search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, exercises)
}

//Esto queda completo
