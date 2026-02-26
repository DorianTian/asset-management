package service

import (
	"fmt"
	"time"

	"asset-management-platform/backend/internal/dao"
	"asset-management-platform/backend/internal/model"

	"github.com/google/uuid"
)

type CategoryService struct {
	dao *dao.Dao
}

func NewCategoryService(d *dao.Dao) *CategoryService {
	return &CategoryService{dao: d}
}

func (s *CategoryService) Create(cat *model.Category) error {
	cat.ID = uuid.New().String()
	cat.FQNHash = model.HashFQN(cat.FQN)
	cat.Version = 0.1
	return s.dao.Category.Create(cat)
}

func (s *CategoryService) GetByID(id string) (*model.Category, error) {
	return s.dao.Category.GetByID(id)
}

func (s *CategoryService) Update(id string, req map[string]interface{}) (*model.Category, error) {
	existing, err := s.dao.Category.GetByID(id)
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

	affected, err := s.dao.Category.Update(id, updates)
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, fmt.Errorf("conflict: category has been modified")
	}
	return s.dao.Category.GetByID(id)
}

func (s *CategoryService) Delete(id string) error {
	cat, err := s.dao.Category.GetByID(id)
	if err != nil {
		return err
	}

	return s.dao.Transaction(func(tx *dao.Dao) error {
		now := time.Now().UnixMilli()

		children, _ := tx.Category.ListByFQNPrefix(cat.FQN)
		allCats := append([]model.Category{*cat}, children...)

		for _, c := range allCats {
			newFQNHash := fmt.Sprintf("%s:%d", c.FQNHash, now)
			tx.Category.Update(c.ID, map[string]interface{}{
				"deleted_at": now,
				"fqn_hash":   newFQNHash,
			})
			tx.Category.DeleteUsageByCategoryFQNHash(c.FQNHash)
			tx.Relation.DeleteByEntityIDAndRelation(c.ID, "MANAGES")
		}
		return nil
	})
}

func (s *CategoryService) ListTree(categoryType string) ([]model.Category, error) {
	all, err := s.dao.Category.ListByType(categoryType)
	if err != nil {
		return nil, err
	}
	return buildCategoryTree(all), nil
}

func (s *CategoryService) AddUsage(categoryFQNHash, entityFQNHash string) error {
	usage := &model.CategoryUsage{
		ID:              uuid.New().String(),
		CategoryFQNHash: categoryFQNHash,
		EntityFQNHash:   entityFQNHash,
	}
	return s.dao.Category.CreateUsage(usage)
}

func (s *CategoryService) RemoveUsage(categoryFQNHash, entityFQNHash string) error {
	return s.dao.Category.DeleteUsage(categoryFQNHash, entityFQNHash)
}

func (s *CategoryService) GetDeleteImpact(id string) (map[string]interface{}, error) {
	cat, err := s.dao.Category.GetByID(id)
	if err != nil {
		return nil, err
	}

	children, _ := s.dao.Category.ListByFQNPrefix(cat.FQN)
	allCats := append([]model.Category{*cat}, children...)

	fqnHashes := make([]string, len(allCats))
	for i, c := range allCats {
		fqnHashes[i] = c.FQNHash
	}

	assetCount, _ := s.dao.Category.CountUsageByCategoryFQNHashes(fqnHashes)

	return map[string]interface{}{
		"category":        cat,
		"sub_categories":  len(children),
		"affected_assets": assetCount,
	}, nil
}

func buildCategoryTree(cats []model.Category) []model.Category {
	hashMap := make(map[string]*model.Category)
	for i := range cats {
		cats[i].Children = nil
		hashMap[cats[i].FQNHash] = &cats[i]
	}

	var roots []*model.Category
	for i := range cats {
		c := &cats[i]
		if c.ParentFQNHash == nil || *c.ParentFQNHash == "" {
			roots = append(roots, c)
		} else if parent, ok := hashMap[*c.ParentFQNHash]; ok {
			parent.Children = append(parent.Children, *c)
		}
	}

	result := make([]model.Category, 0, len(roots))
	for _, r := range roots {
		result = append(result, *r)
	}
	return result
}
