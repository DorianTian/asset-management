package dao

import (
	"asset-management-platform/backend/internal/model"

	"gorm.io/gorm"
)

// RelationDao defines the data access interface for entity_relationship operations.
type RelationDao interface {
	Create(rel *model.EntityRelationship) error
	Delete(fromID, toID, relation string) error
	DeleteByEntityID(entityID string) error
	DeleteByEntityIDAndRelation(entityID, relation string) error
	List(fromID, toID, relation string) ([]model.EntityRelationship, error)
	ListByEntityAndRelation(entityID, relation string) ([]model.EntityRelationship, error)
}

type relationDao struct {
	db *gorm.DB
}

func (d *relationDao) Create(rel *model.EntityRelationship) error {
	return d.db.Create(rel).Error
}

func (d *relationDao) Delete(fromID, toID, relation string) error {
	return d.db.Where("from_id = ? AND to_id = ? AND relation = ?", fromID, toID, relation).
		Delete(&model.EntityRelationship{}).Error
}

func (d *relationDao) DeleteByEntityID(entityID string) error {
	return d.db.Where("from_id = ? OR to_id = ?", entityID, entityID).
		Delete(&model.EntityRelationship{}).Error
}

func (d *relationDao) DeleteByEntityIDAndRelation(entityID, relation string) error {
	return d.db.Where("(from_id = ? OR to_id = ?) AND relation = ?", entityID, entityID, relation).
		Delete(&model.EntityRelationship{}).Error
}

func (d *relationDao) List(fromID, toID, relation string) ([]model.EntityRelationship, error) {
	var rels []model.EntityRelationship
	query := d.db.Model(&model.EntityRelationship{})

	if fromID != "" {
		query = query.Where("from_id = ?", fromID)
	}
	if toID != "" {
		query = query.Where("to_id = ?", toID)
	}
	if relation != "" {
		query = query.Where("relation = ?", relation)
	}

	err := query.Find(&rels).Error
	return rels, err
}

func (d *relationDao) ListByEntityAndRelation(entityID, relation string) ([]model.EntityRelationship, error) {
	var rels []model.EntityRelationship
	err := d.db.Where("(from_id = ? OR to_id = ?) AND relation = ?", entityID, entityID, relation).
		Find(&rels).Error
	return rels, err
}
