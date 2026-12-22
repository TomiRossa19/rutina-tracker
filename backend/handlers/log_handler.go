// backend/handlers/log_handler.go
package handlers

import (
	"REC_CODERS/backend/repositories"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LogHandler struct {
	repo *repositories.LogRepository
}

func NewLogHandler(repo *repositories.LogRepository) *LogHandler {
	return &LogHandler{repo: repo}
}

func (h *LogHandler) GetLogs(c *gin.Context) {
	logs, err := h.repo.GetAllLogs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener logs"})
		return
	}
	c.JSON(http.StatusOK, logs)
}
