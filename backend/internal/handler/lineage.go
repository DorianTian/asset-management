package handler

import (
	"net/http"
	"strconv"

	"asset-management-platform/backend/internal/model"
	"asset-management-platform/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type LineageHandler struct {
	svc *service.LineageService
}

func NewLineageHandler(svc *service.LineageService) *LineageHandler {
	return &LineageHandler{svc: svc}
}

func (h *LineageHandler) GetLineage(c *gin.Context) {
	entityID := c.Param("entityId")
	depth := 3
	if d := c.Query("depth"); d != "" {
		if v, err := strconv.Atoi(d); err == nil && v > 0 {
			depth = v
		}
	}
	graph, err := h.svc.GetLineage(entityID, depth)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(graph))
}
