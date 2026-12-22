package handlers

import (
	"REC_CODERS/backend/dto"
	"REC_CODERS/backend/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type StatsHandler struct {
	service services.StatsServiceInterface
}

func NewStatsHandler(service services.StatsServiceInterface) *StatsHandler {
	return &StatsHandler{service: service}
}

// 📌 GET /stats/global
func (h *StatsHandler) GetGlobalStats(c *gin.Context) {
	stats, err := h.service.GetGlobalStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.GlobalStatsResponse(stats))
}
