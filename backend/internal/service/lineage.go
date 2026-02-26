package service

import (
	"asset-management-platform/backend/internal/dao"
)

type LineageService struct {
	dao *dao.Dao
}

type LineageNode struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	FQN         string `json:"fqn"`
	EntityType  string `json:"entity_type"`
	DisplayName string `json:"display_name,omitempty"`
}

type LineageEdge struct {
	FromID string `json:"from_id"`
	ToID   string `json:"to_id"`
}

type LineageGraph struct {
	Nodes []LineageNode `json:"nodes"`
	Edges []LineageEdge `json:"edges"`
}

func NewLineageService(d *dao.Dao) *LineageService {
	return &LineageService{dao: d}
}

func (s *LineageService) GetLineage(entityID string, depth int) (*LineageGraph, error) {
	if depth <= 0 {
		depth = 3
	}

	visited := map[string]bool{}
	edgeSet := map[string]bool{}
	var nodes []LineageNode
	var edges []LineageEdge

	queue := []string{entityID}
	visited[entityID] = true
	currentDepth := 0

	for len(queue) > 0 && currentDepth < depth {
		var nextQueue []string
		for _, id := range queue {
			rels, err := s.dao.Relation.ListByEntityAndRelation(id, "UPSTREAM")
			if err != nil {
				continue
			}
			for _, rel := range rels {
				edgeKey := rel.FromID + "->" + rel.ToID
				if !edgeSet[edgeKey] {
					edges = append(edges, LineageEdge{FromID: rel.FromID, ToID: rel.ToID})
					edgeSet[edgeKey] = true
				}
				for _, neighborID := range []string{rel.FromID, rel.ToID} {
					if !visited[neighborID] {
						visited[neighborID] = true
						nextQueue = append(nextQueue, neighborID)
					}
				}
			}
		}
		queue = nextQueue
		currentDepth++
	}

	for id := range visited {
		entity, err := s.dao.Entity.GetByID(id)
		if err != nil {
			nodes = append(nodes, LineageNode{ID: id, Name: id, EntityType: "unknown"})
			continue
		}
		node := LineageNode{
			ID:         entity.ID,
			Name:       entity.Name,
			FQN:        entity.FQN,
			EntityType: entity.EntityType,
		}
		if entity.DisplayName != nil {
			node.DisplayName = *entity.DisplayName
		}
		nodes = append(nodes, node)
	}

	return &LineageGraph{Nodes: nodes, Edges: edges}, nil
}
