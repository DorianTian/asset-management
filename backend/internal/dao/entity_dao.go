package dao

import (
	"asset-management-platform/backend/internal/model"

	"gorm.io/gorm"
)

// EntityDao defines the data access interface for entity operations.
type EntityDao interface {
	Create(entity *model.Entity) error
	GetByID(id string) (*model.Entity, error)
	GetByFQNHash(fqnHash string) (*model.Entity, error)
	Update(id string, updates map[string]interface{}) (int64, error)
	UpdateWithVersion(id string, oldVersion float64, updates map[string]interface{}) (int64, error)
	List(entityType string, offset, limit int) ([]model.Entity, int64, error)
	ListByIDs(ids []string) ([]model.Entity, error)
	ListByFQNHashes(hashes []string) ([]model.Entity, error)
}

type entityDao struct {
	db *gorm.DB
}

func (d *entityDao) Create(entity *model.Entity) error {
	return d.db.Create(entity).Error
}

func (d *entityDao) GetByID(id string) (*model.Entity, error) {
	var entity model.Entity
	err := d.db.Where("id = ? AND deleted_at IS NULL", id).First(&entity).Error
	if err != nil {
		return nil, err
	}
	return &entity, nil
}

func (d *entityDao) GetByFQNHash(fqnHash string) (*model.Entity, error) {
	var entity model.Entity
	err := d.db.Where("fqn_hash = ? AND deleted_at IS NULL", fqnHash).First(&entity).Error
	if err != nil {
		return nil, err
	}
	return &entity, nil
}

func (d *entityDao) Update(id string, updates map[string]interface{}) (int64, error) {
	result := d.db.Model(&model.Entity{}).Where("id = ? AND deleted_at IS NULL", id).Updates(updates)
	return result.RowsAffected, result.Error
}

// UpdateWithVersion performs an optimistic-lock update: WHERE id = ? AND version = oldVersion
func (d *entityDao) UpdateWithVersion(id string, oldVersion float64, updates map[string]interface{}) (int64, error) {
	result := d.db.Model(&model.Entity{}).
		Where("id = ? AND version = ? AND deleted_at IS NULL", id, oldVersion).
		Updates(updates)
	return result.RowsAffected, result.Error
}

func (d *entityDao) List(entityType string, offset, limit int) ([]model.Entity, int64, error) {
	var entities []model.Entity
	var total int64

	query := d.db.Model(&model.Entity{}).Where("deleted_at IS NULL")
	if entityType != "" {
		query = query.Where("entity_type = ?", entityType)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("updated_at DESC").Offset(offset).Limit(limit).Find(&entities).Error
	return entities, total, err
}

func (d *entityDao) ListByIDs(ids []string) ([]model.Entity, error) {
	var entities []model.Entity
	if len(ids) == 0 {
		return entities, nil
	}
	err := d.db.Where("id IN ? AND deleted_at IS NULL", ids).Find(&entities).Error
	return entities, err
}

func (d *entityDao) ListByFQNHashes(hashes []string) ([]model.Entity, error) {
	var entities []model.Entity
	if len(hashes) == 0 {
		return entities, nil
	}
	err := d.db.Where("fqn_hash IN ? AND deleted_at IS NULL", hashes).Find(&entities).Error
	return entities, err
}
