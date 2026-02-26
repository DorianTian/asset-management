package handler

import (
	"net/http"

	"asset-management-platform/backend/internal/model"
	"asset-management-platform/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	svc *service.CategoryService
}

func NewCategoryHandler(svc *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{svc: svc}
}

func (h *CategoryHandler) Create(c *gin.Context) {
	var cat model.Category
	if err := c.ShouldBindJSON(&cat); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}
	if cat.FQN == "" || cat.Name == "" || cat.CategoryType == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "fqn, name and category_type are required"))
		return
	}
	if err := h.svc.Create(&cat); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusCreated, model.SuccessResponse(cat))
}

func (h *CategoryHandler) List(c *gin.Context) {
	categoryType := c.DefaultQuery("type", "asset")
	tree, err := h.svc.ListTree(categoryType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(tree))
}

func (h *CategoryHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}
	updated, err := h.svc.Update(id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(updated))
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

type CategoryUsageRequest struct {
	CategoryFQNHash string `json:"category_fqn_hash" binding:"required"`
	EntityFQNHash   string `json:"entity_fqn_hash" binding:"required"`
}

func (h *CategoryHandler) AddUsage(c *gin.Context) {
	var req CategoryUsageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}
	if err := h.svc.AddUsage(req.CategoryFQNHash, req.EntityFQNHash); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusCreated, model.SuccessResponse(nil))
}

func (h *CategoryHandler) RemoveUsage(c *gin.Context) {
	var req CategoryUsageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}
	if err := h.svc.RemoveUsage(req.CategoryFQNHash, req.EntityFQNHash); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

func (h *CategoryHandler) GetDeleteImpact(c *gin.Context) {
	id := c.Param("id")
	impact, err := h.svc.GetDeleteImpact(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(impact))
}
