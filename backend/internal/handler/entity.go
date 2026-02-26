package handler

import (
	"net/http"

	"asset-management-platform/backend/internal/model"
	"asset-management-platform/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type EntityHandler struct {
	svc *service.EntityService
}

func NewEntityHandler(svc *service.EntityService) *EntityHandler {
	return &EntityHandler{svc: svc}
}

func (h *EntityHandler) Create(c *gin.Context) {
	var entity model.Entity
	if err := c.ShouldBindJSON(&entity); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}
	if entity.FQN == "" || entity.EntityType == "" || entity.Name == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "fqn, entity_type and name are required"))
		return
	}
	if err := h.svc.Create(&entity); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusCreated, model.SuccessResponse(entity))
}

func (h *EntityHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	entity, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "entity not found"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(entity))
}

func (h *EntityHandler) GetByFQN(c *gin.Context) {
	fqn := c.Param("fqn")
	entity, err := h.svc.GetByFQN(fqn)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "entity not found"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(entity))
}

func (h *EntityHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}
	updated, err := h.svc.Update(id, req)
	if err != nil {
		if err.Error() == "conflict: entity has been modified by another request" {
			c.JSON(http.StatusConflict, model.ErrorResponse(409, err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(updated))
}

func (h *EntityHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

func (h *EntityHandler) List(c *gin.Context) {
	entityType := c.Query("type")
	var page model.PageRequest
	if err := c.ShouldBindQuery(&page); err != nil {
		page = model.PageRequest{Page: 1, Size: 20}
	}
	result, err := h.svc.List(entityType, page)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(result))
}
