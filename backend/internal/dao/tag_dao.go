package dao

import (
	"asset-management-platform/backend/internal/model"

	"gorm.io/gorm"
)

// TagDao defines the data access interface for tag and tag_usage operations.
type TagDao interface {
	// Tag CRUD
	Create(tag *model.Tag) error
	GetByID(id string) (*model.Tag, error)
	GetByFQNHash(fqnHash string) (*model.Tag, error)
	Update(id string, updates map[string]interface{}) (int64, error)
	UpdateByCondition(condition map[string]interface{}, updates map[string]interface{}) error
	ListAll() ([]model.Tag, error)
	ListByFQNPrefix(prefix string) ([]model.Tag, error)

	// Tag Usage
	CreateUsage(usage *model.TagUsage) error
	DeleteUsage(tagFQNHash, entityFQNHash string) error
	DeleteUsageByTagFQNHash(tagFQNHash string) error
	DeleteUsageByEntityFQNHash(entityFQNHash string) error
	ListUsageByEntity(entityFQNHash string) ([]model.TagUsage, error)
}

type tagDao struct {
	db *gorm.DB
}

func (d *tagDao) Create(tag *model.Tag) error {
	return d.db.Create(tag).Error
}

func (d *tagDao) GetByID(id string) (*model.Tag, error) {
	var tag model.Tag
	err := d.db.Where("id = ? AND deleted_at IS NULL", id).First(&tag).Error
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

func (d *tagDao) GetByFQNHash(fqnHash string) (*model.Tag, error) {
	var tag model.Tag
	err := d.db.Where("fqn_hash = ? AND deleted_at IS NULL", fqnHash).First(&tag).Error
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

func (d *tagDao) Update(id string, updates map[string]interface{}) (int64, error) {
	result := d.db.Model(&model.Tag{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected, result.Error
}

func (d *tagDao) UpdateByCondition(condition map[string]interface{}, updates map[string]interface{}) error {
	query := d.db.Model(&model.Tag{})
	for k, v := range condition {
		query = query.Where(k, v)
	}
	return query.Updates(updates).Error
}

func (d *tagDao) ListAll() ([]model.Tag, error) {
	var tags []model.Tag
	err := d.db.Where("deleted_at IS NULL").Order("fqn ASC").Find(&tags).Error
	return tags, err
}

func (d *tagDao) ListByFQNPrefix(prefix string) ([]model.Tag, error) {
	var tags []model.Tag
	err := d.db.Where("fqn LIKE ? AND deleted_at IS NULL", prefix+".%").Find(&tags).Error
	return tags, err
}

// Tag Usage operations

func (d *tagDao) CreateUsage(usage *model.TagUsage) error {
	return d.db.Create(usage).Error
}

func (d *tagDao) DeleteUsage(tagFQNHash, entityFQNHash string) error {
	return d.db.Where("tag_fqn_hash = ? AND entity_fqn_hash = ?", tagFQNHash, entityFQNHash).
		Delete(&model.TagUsage{}).Error
}

func (d *tagDao) DeleteUsageByTagFQNHash(tagFQNHash string) error {
	return d.db.Where("tag_fqn_hash = ?", tagFQNHash).Delete(&model.TagUsage{}).Error
}

func (d *tagDao) DeleteUsageByEntityFQNHash(entityFQNHash string) error {
	return d.db.Where("entity_fqn_hash = ?", entityFQNHash).Delete(&model.TagUsage{}).Error
}

func (d *tagDao) ListUsageByEntity(entityFQNHash string) ([]model.TagUsage, error) {
	var usages []model.TagUsage
	err := d.db.Where("entity_fqn_hash = ?", entityFQNHash).Find(&usages).Error
	return usages, err
}
