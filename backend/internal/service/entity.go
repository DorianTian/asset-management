package service

import (
	"fmt"
	"time"

	"asset-management-platform/backend/internal/dao"
	"asset-management-platform/backend/internal/es"
	"asset-management-platform/backend/internal/model"

	"github.com/google/uuid"
)

type EntityService struct {
	dao *dao.Dao
	es  *es.Client
}

func NewEntityService(d *dao.Dao, esClient *es.Client) *EntityService {
	return &EntityService{dao: d, es: esClient}
}

func (s *EntityService) Create(entity *model.Entity) error {
	entity.ID = uuid.New().String()
	entity.FQNHash = model.HashFQN(entity.FQN)
	entity.Version = 0.1
	if err := s.dao.Entity.Create(entity); err != nil {
		return err
	}
	s.syncToES(entity)
	return nil
}

func (s *EntityService) GetByID(id string) (*model.Entity, error) {
	return s.dao.Entity.GetByID(id)
}

func (s *EntityService) GetByFQN(fqn string) (*model.Entity, error) {
	fqnHash := model.HashFQN(fqn)
	return s.dao.Entity.GetByFQNHash(fqnHash)
}

func (s *EntityService) Update(id string, req map[string]interface{}) (*model.Entity, error) {
	existing, err := s.dao.Entity.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Optimistic lock: check version
	newVersion := existing.Version + 0.1
	updates := map[string]interface{}{
		"version": newVersion,
	}
	for k, v := range req {
		switch k {
		case "name", "display_name", "description", "owner", "json":
			updates[k] = v
		}
	}

	// Use WHERE version = oldVersion for optimistic lock
	affected, err := s.dao.Entity.UpdateWithVersion(id, existing.Version, updates)
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, fmt.Errorf("conflict: entity has been modified by another request")
	}

	updated, _ := s.dao.Entity.GetByID(id)
	if updated != nil {
		s.syncToES(updated)
	}
	return updated, nil
}

func (s *EntityService) Delete(id string) error {
	entity, err := s.dao.Entity.GetByID(id)
	if err != nil {
		return err
	}

	return s.dao.Transaction(func(tx *dao.Dao) error {
		now := time.Now().UnixMilli()
		newFQNHash := fmt.Sprintf("%s:%d", entity.FQNHash, now)

		if _, err := tx.Entity.Update(id, map[string]interface{}{
			"deleted_at": now,
			"fqn_hash":   newFQNHash,
		}); err != nil {
			return err
		}

		// Cascade: physical delete related records
		tx.Tag.DeleteUsageByEntityFQNHash(entity.FQNHash)
		tx.Category.DeleteUsageByEntityFQNHash(entity.FQNHash)
		tx.Relation.DeleteByEntityID(id)

		if s.es != nil {
			s.es.DeleteDocument(entity.ID)
		}
		return nil
	})
}

func (s *EntityService) List(entityType string, page model.PageRequest) (*model.PageResult[model.Entity], error) {
	page.Normalize()
	entities, total, err := s.dao.Entity.List(entityType, page.Offset(), page.Size)
	if err != nil {
		return nil, err
	}
	return &model.PageResult[model.Entity]{
		List:  entities,
		Total: total,
		Page:  page.Page,
		Size:  page.Size,
	}, nil
}

func (s *EntityService) syncToES(entity *model.Entity) {
	if s.es == nil {
		return
	}
	doc := es.EntityDoc{
		ID:         entity.ID,
		FQN:        entity.FQN,
		EntityType: entity.EntityType,
		Name:       entity.Name,
		CreatedAt:  entity.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:  entity.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		Deleted:    false,
	}
	if entity.DisplayName != nil {
		doc.DisplayName = *entity.DisplayName
	}
	if entity.Description != nil {
		doc.Description = *entity.Description
	}
	if entity.Owner != nil {
		doc.Owner = *entity.Owner
	}
	if entity.JSON != nil {
		if cols, ok := entity.JSON["columns"]; ok {
			if colList, ok := cols.([]interface{}); ok {
				var names []string
				for _, c := range colList {
					if m, ok := c.(map[string]interface{}); ok {
						if name, ok := m["name"].(string); ok {
							names = append(names, name)
						}
					}
				}
				doc.Columns = joinStrings(names, " ")
			}
		}
	}
	s.es.IndexDocument(doc)
}

func joinStrings(ss []string, sep string) string {
	r := ""
	for i, s := range ss {
		if i > 0 {
			r += sep
		}
		r += s
	}
	return r
}
