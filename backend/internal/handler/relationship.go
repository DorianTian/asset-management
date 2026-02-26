package handler

import (
	"net/http"

	"asset-management-platform/backend/internal/dao"
	"asset-management-platform/backend/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type RelationshipHandler struct {
	dao *dao.Dao
}

func NewRelationshipHandler(d *dao.Dao) *RelationshipHandler {
	return &RelationshipHandler{dao: d}
}

func (h *RelationshipHandler) Create(c *gin.Context) {
	var rel model.EntityRelationship
	if err := c.ShouldBindJSON(&rel); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}
	if rel.FromID == "" || rel.ToID == "" || rel.Relation == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "from_id, to_id and relation are required"))
		return
	}
	rel.ID = uuid.New().String()
	if err := h.dao.Relation.Create(&rel); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusCreated, model.SuccessResponse(rel))
}

type DeleteRelRequest struct {
	FromID   string `json:"from_id" binding:"required"`
	ToID     string `json:"to_id" binding:"required"`
	Relation string `json:"relation" binding:"required"`
}

func (h *RelationshipHandler) Delete(c *gin.Context) {
	var req DeleteRelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}
	if err := h.dao.Relation.Delete(req.FromID, req.ToID, req.Relation); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

func (h *RelationshipHandler) List(c *gin.Context) {
	fromID := c.Query("from_id")
	toID := c.Query("to_id")
	relation := c.Query("relation")

	rels, err := h.dao.Relation.List(fromID, toID, relation)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(rels))
}
