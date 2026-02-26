package service

import (
	"fmt"
	"time"

	"asset-management-platform/backend/internal/dao"
	"asset-management-platform/backend/internal/model"

	"github.com/google/uuid"
)

type TagService struct {
	dao *dao.Dao
}

func NewTagService(d *dao.Dao) *TagService {
	return &TagService{dao: d}
}

func (s *TagService) Create(tag *model.Tag) error {
	tag.ID = uuid.New().String()
	tag.FQNHash = model.HashFQN(tag.FQN)
	tag.Version = 0.1
	return s.dao.Tag.Create(tag)
}

func (s *TagService) GetByID(id string) (*model.Tag, error) {
	return s.dao.Tag.GetByID(id)
}

func (s *TagService) Update(id string, req map[string]interface{}) (*model.Tag, error) {
	existing, err := s.dao.Tag.GetByID(id)
	if err != nil {
		return nil, err
	}

	newVersion := existing.Version + 0.1
	updates := map[string]interface{}{"version": newVersion}
	for k, v := range req {
		switch k {
		case "name", "display_name", "description":
			updates[k] = v
		}
	}

	affected, err := s.dao.Tag.Update(id, updates)
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, fmt.Errorf("conflict: tag has been modified")
	}
	return s.dao.Tag.GetByID(id)
}

func (s *TagService) Delete(id string) error {
	tag, err := s.dao.Tag.GetByID(id)
	if err != nil {
		return err
	}

	return s.dao.Transaction(func(tx *dao.Dao) error {
		now := time.Now().UnixMilli()

		// Cascade soft-delete children by FQN prefix
		children, _ := tx.Tag.ListByFQNPrefix(tag.FQN)
		allTags := append([]model.Tag{*tag}, children...)

		for _, t := range allTags {
			newFQNHash := fmt.Sprintf("%s:%d", t.FQNHash, now)
			tx.Tag.Update(t.ID, map[string]interface{}{
				"deleted_at": now,
				"fqn_hash":   newFQNHash,
			})
			tx.Tag.DeleteUsageByTagFQNHash(t.FQNHash)
		}
		return nil
	})
}

func (s *TagService) ListTree() ([]model.Tag, error) {
	all, err := s.dao.Tag.ListAll()
	if err != nil {
		return nil, err
	}
	return buildTagTree(all), nil
}

func (s *TagService) AddUsage(tagFQNHash, entityFQNHash, labelType, state string, source *string) error {
	usage := &model.TagUsage{
		ID:            uuid.New().String(),
		TagFQNHash:    tagFQNHash,
		EntityFQNHash: entityFQNHash,
		LabelType:     labelType,
		State:         state,
		Source:        source,
	}
	return s.dao.Tag.CreateUsage(usage)
}

func (s *TagService) RemoveUsage(tagFQNHash, entityFQNHash string) error {
	return s.dao.Tag.DeleteUsage(tagFQNHash, entityFQNHash)
}

func (s *TagService) GetUsagesByEntity(entityFQNHash string) ([]map[string]interface{}, error) {
	usages, err := s.dao.Tag.ListUsageByEntity(entityFQNHash)
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	for _, u := range usages {
		tag, err := s.dao.Tag.GetByFQNHash(u.TagFQNHash)
		if err != nil {
			continue
		}
		result = append(result, map[string]interface{}{
			"usage": u,
			"tag":   tag,
		})
	}
	return result, nil
}

func buildTagTree(tags []model.Tag) []model.Tag {
	hashMap := make(map[string]*model.Tag)
	for i := range tags {
		tags[i].Children = nil
		hashMap[tags[i].FQNHash] = &tags[i]
	}

	var roots []*model.Tag
	for i := range tags {
		t := &tags[i]
		if t.ParentFQNHash == nil || *t.ParentFQNHash == "" {
			roots = append(roots, t)
		} else if parent, ok := hashMap[*t.ParentFQNHash]; ok {
			parent.Children = append(parent.Children, *t)
		}
	}

	result := make([]model.Tag, 0, len(roots))
	for _, r := range roots {
		result = append(result, *r)
	}
	return result
}
