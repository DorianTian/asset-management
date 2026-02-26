package handler

import (
	"net/http"

	"asset-management-platform/backend/internal/model"
	"asset-management-platform/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type ConnectorHandler struct {
	svc *service.ConnectorService
}

func NewConnectorHandler(svc *service.ConnectorService) *ConnectorHandler {
	return &ConnectorHandler{svc: svc}
}

func (h *ConnectorHandler) RunMock(c *gin.Context) {
	result, err := h.svc.RunMock()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(result))
}
