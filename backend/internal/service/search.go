package service

import (
	"asset-management-platform/backend/internal/es"
)

type SearchService struct {
	esClient *es.Client
}

func NewSearchService(esClient *es.Client) *SearchService {
	return &SearchService{esClient: esClient}
}

func (s *SearchService) Search(query, entityType string, tags []string, page, size int) (*es.SearchResult, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	return s.esClient.Search(query, entityType, tags, page, size)
}
