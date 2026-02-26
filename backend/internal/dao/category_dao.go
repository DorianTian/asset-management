package dao

import (
	"asset-management-platform/backend/internal/model"

	"gorm.io/gorm"
)

// CategoryDao defines the data access interface for category and category_usage operations.
type CategoryDao interface {
	// Category CRUD
	Create(cat *model.Category) error
	GetByID(id string) (*model.Category, error)
	GetByFQNHash(fqnHash string) (*model.Category, error)
	Update(id string, updates map[string]interface{}) (int64, error)
	ListByType(categoryType string) ([]model.Category, error)
	ListByFQNPrefix(prefix string) ([]model.Category, error)

	// Category Usage
	CreateUsage(usage *model.CategoryUsage) error
	DeleteUsage(categoryFQNHash, entityFQNHash string) error
	DeleteUsageByCategoryFQNHash(categoryFQNHash string) error
	DeleteUsageByEntityFQNHash(entityFQNHash string) error
	ListUsageByCategory(categoryFQNHash string) ([]model.CategoryUsage, error)
	CountUsageByCategoryFQNHashes(fqnHashes []string) (int64, error)
}

type categoryDao struct {
	db *gorm.DB
}

func (d *categoryDao) Create(cat *model.Category) error {
	return d.db.Create(cat).Error
}

func (d *categoryDao) GetByID(id string) (*model.Category, error) {
	var cat model.Category
	err := d.db.Where("id = ? AND deleted_at IS NULL", id).First(&cat).Error
	if err != nil {
		return nil, err
	}
	return &cat, nil
}

func (d *categoryDao) GetByFQNHash(fqnHash string) (*model.Category, error) {
	var cat model.Category
	err := d.db.Where("fqn_hash = ? AND deleted_at IS NULL", fqnHash).First(&cat).Error
	if err != nil {
		return nil, err
	}
	return &cat, nil
}

func (d *categoryDao) Update(id string, updates map[string]interface{}) (int64, error) {
	result := d.db.Model(&model.Category{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected, result.Error
}

func (d *categoryDao) ListByType(categoryType string) ([]model.Category, error) {
	var cats []model.Category
	err := d.db.Where("category_type = ? AND deleted_at IS NULL", categoryType).
		Order("fqn ASC").Find(&cats).Error
	return cats, err
}

func (d *categoryDao) ListByFQNPrefix(prefix string) ([]model.Category, error) {
	var cats []model.Category
	err := d.db.Where("fqn LIKE ? AND deleted_at IS NULL", prefix+".%").Find(&cats).Error
	return cats, err
}

// Category Usage operations

func (d *categoryDao) CreateUsage(usage *model.CategoryUsage) error {
	return d.db.Create(usage).Error
}

func (d *categoryDao) DeleteUsage(categoryFQNHash, entityFQNHash string) error {
	return d.db.Where("category_fqn_hash = ? AND entity_fqn_hash = ?", categoryFQNHash, entityFQNHash).
		Delete(&model.CategoryUsage{}).Error
}

func (d *categoryDao) DeleteUsageByCategoryFQNHash(categoryFQNHash string) error {
	return d.db.Where("category_fqn_hash = ?", categoryFQNHash).Delete(&model.CategoryUsage{}).Error
}

func (d *categoryDao) DeleteUsageByEntityFQNHash(entityFQNHash string) error {
	return d.db.Where("entity_fqn_hash = ?", entityFQNHash).Delete(&model.CategoryUsage{}).Error
}

func (d *categoryDao) ListUsageByCategory(categoryFQNHash string) ([]model.CategoryUsage, error) {
	var usages []model.CategoryUsage
	err := d.db.Where("category_fqn_hash = ?", categoryFQNHash).Find(&usages).Error
	return usages, err
}

func (d *categoryDao) CountUsageByCategoryFQNHashes(fqnHashes []string) (int64, error) {
	if len(fqnHashes) == 0 {
		return 0, nil
	}
	var count int64
	err := d.db.Model(&model.CategoryUsage{}).
		Where("category_fqn_hash IN ?", fqnHashes).Count(&count).Error
	return count, err
}
