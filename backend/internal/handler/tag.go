package handler

import (
	"net/http"

	"asset-management-platform/backend/internal/model"
	"asset-management-platform/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type TagHandler struct {
	svc *service.TagService
}

func NewTagHandler(svc *service.TagService) *TagHandler {
	return &TagHandler{svc: svc}
}

func (h *TagHandler) Create(c *gin.Context) {
	var tag model.Tag
	if err := c.ShouldBindJSON(&tag); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}
	if tag.FQN == "" || tag.Name == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "fqn and name are required"))
		return
	}
	if err := h.svc.Create(&tag); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusCreated, model.SuccessResponse(tag))
}

func (h *TagHandler) List(c *gin.Context) {
	tree, err := h.svc.ListTree()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(tree))
}

func (h *TagHandler) Update(c *gin.Context) {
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

func (h *TagHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

type TagUsageRequest struct {
	TagFQNHash    string  `json:"tag_fqn_hash" binding:"required"`
	EntityFQNHash string  `json:"entity_fqn_hash" binding:"required"`
	LabelType     string  `json:"label_type"`
	State         string  `json:"state"`
	Source        *string `json:"source"`
}

func (h *TagHandler) AddUsage(c *gin.Context) {
	var req TagUsageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}
	if req.LabelType == "" {
		req.LabelType = "Manual"
	}
	if req.State == "" {
		req.State = "Confirmed"
	}
	if err := h.svc.AddUsage(req.TagFQNHash, req.EntityFQNHash, req.LabelType, req.State, req.Source); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusCreated, model.SuccessResponse(nil))
}

func (h *TagHandler) RemoveUsage(c *gin.Context) {
	var req TagUsageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}
	if err := h.svc.RemoveUsage(req.TagFQNHash, req.EntityFQNHash); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

func (h *TagHandler) GetUsagesByEntity(c *gin.Context) {
	entityFQNHash := c.Param("entityFqnHash")
	usages, err := h.svc.GetUsagesByEntity(entityFQNHash)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(usages))
}
