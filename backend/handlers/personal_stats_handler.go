package handlers

import (
	"REC_CODERS/backend/dto"
	"REC_CODERS/backend/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PersonalStatsHandler struct {
	service services.PersonalStatsServiceInterface
}

func NewPersonalStatsHandler(service services.PersonalStatsServiceInterface) *PersonalStatsHandler {
	return &PersonalStatsHandler{service: service}
}

// 📌 GET /user/stats
func (h *PersonalStatsHandler) GetPersonalStats(c *gin.Context) {
	// Obtener userID desde el contexto (middleware JWT)
	userID, ok := c.Get("user_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	stats, err := h.service.GetPersonalStats(userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.PersonalStatsResponse(stats))
}
