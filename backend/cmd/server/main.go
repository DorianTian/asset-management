package main

import (
	"log"
	"os"

	"asset-management-platform/backend/internal/config"
	"asset-management-platform/backend/internal/dao"
	"asset-management-platform/backend/internal/es"
	"asset-management-platform/backend/internal/handler"
	"asset-management-platform/backend/internal/router"
	"asset-management-platform/backend/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	cfg := config.Load()

	// Initialize MySQL
	db, err := gorm.Open(mysql.Open(cfg.DB.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}
	log.Println("MySQL connected successfully")

	// Initialize Elasticsearch
	esClient, err := es.NewClient(cfg.ES.URL)
	if err != nil {
		log.Printf("WARNING: Elasticsearch initialization failed: %v", err)
	} else {
		// Load and create ES index mapping
		mappingFile := os.Getenv("ES_MAPPING_PATH")
		if mappingFile == "" {
			mappingFile = "deploy/elasticsearch/mappings/entity_index.json"
		}
		if mapping, err := os.ReadFile(mappingFile); err == nil {
			if err := esClient.EnsureIndex(mapping); err != nil {
				log.Printf("WARNING: Failed to create ES index: %v", err)
			}
		} else {
			log.Printf("WARNING: ES mapping file not found at %s", mappingFile)
		}
	}

	// Initialize DAO layer
	d := dao.New(db)

	// Initialize services
	entitySvc := service.NewEntityService(d, esClient)
	tagSvc := service.NewTagService(d)
	categorySvc := service.NewCategoryService(d)
	lineageSvc := service.NewLineageService(d)
	searchSvc := service.NewSearchService(esClient)
	connectorSvc := service.NewConnectorService(d, entitySvc, tagSvc, categorySvc)

	// Initialize handlers
	handlers := &router.Handlers{
		Entity:       handler.NewEntityHandler(entitySvc),
		Tag:          handler.NewTagHandler(tagSvc),
		Category:     handler.NewCategoryHandler(categorySvc),
		Lineage:      handler.NewLineageHandler(lineageSvc),
		Search:       handler.NewSearchHandler(searchSvc),
		Connector:    handler.NewConnectorHandler(connectorSvc),
		Relationship: handler.NewRelationshipHandler(d),
	}

	// Setup Gin router
	r := gin.Default()
	router.Setup(r, handlers)

	// Start server
	addr := ":" + cfg.Server.Port
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
