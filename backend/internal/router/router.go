package router

import (
	"asset-management-platform/backend/internal/handler"
	"asset-management-platform/backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	Entity       *handler.EntityHandler
	Tag          *handler.TagHandler
	Category     *handler.CategoryHandler
	Lineage      *handler.LineageHandler
	Search       *handler.SearchHandler
	Connector    *handler.ConnectorHandler
	Relationship *handler.RelationshipHandler
}

func Setup(r *gin.Engine, h *Handlers) {
	r.Use(middleware.CORS())

	api := r.Group("/api/v1")
	{
		// Entity routes
		entities := api.Group("/entities")
		{
			entities.POST("", h.Entity.Create)
			entities.GET("", h.Entity.List)
			entities.GET("/:id", h.Entity.GetByID)
			entities.GET("/name/*fqn", h.Entity.GetByFQN)
			entities.PUT("/:id", h.Entity.Update)
			entities.DELETE("/:id", h.Entity.Delete)
		}

		// Tag routes
		tags := api.Group("/tags")
		{
			tags.POST("", h.Tag.Create)
			tags.GET("", h.Tag.List)
			tags.PUT("/:id", h.Tag.Update)
			tags.DELETE("/:id", h.Tag.Delete)
			tags.POST("/usage", h.Tag.AddUsage)
			tags.DELETE("/usage", h.Tag.RemoveUsage)
			tags.GET("/usage/:entityFqnHash", h.Tag.GetUsagesByEntity)
		}

		// Category routes
		categories := api.Group("/categories")
		{
			categories.POST("", h.Category.Create)
			categories.GET("", h.Category.List)
			categories.PUT("/:id", h.Category.Update)
			categories.DELETE("/:id", h.Category.Delete)
			categories.POST("/usage", h.Category.AddUsage)
			categories.DELETE("/usage", h.Category.RemoveUsage)
			categories.GET("/:id/impact", h.Category.GetDeleteImpact)
		}

		// Relationship routes
		relationships := api.Group("/relationships")
		{
			relationships.POST("", h.Relationship.Create)
			relationships.DELETE("", h.Relationship.Delete)
			relationships.GET("", h.Relationship.List)
		}

		// Lineage routes
		api.GET("/lineage/:entityId", h.Lineage.GetLineage)

		// Search routes
		api.GET("/search", h.Search.Search)

		// Connector routes
		api.POST("/connector/run", h.Connector.RunMock)
	}
}
