package model

import "time"

type EntityRelationship struct {
	ID             string    `json:"id" gorm:"primaryKey;size:36"`
	FromID         string    `json:"from_id" gorm:"size:36;index:idx_from_id;not null"`
	FromEntityType string    `json:"from_entity_type" gorm:"size:64;not null"`
	ToID           string    `json:"to_id" gorm:"size:36;index:idx_to_id;not null"`
	ToEntityType   string    `json:"to_entity_type" gorm:"size:64;not null"`
	Relation       string    `json:"relation" gorm:"size:64;index:idx_relation;not null"`
	JSON           JSONMap   `json:"json,omitempty" gorm:"type:json;serializer:json"`
	CreatedAt      time.Time `json:"created_at"`
}

func (EntityRelationship) TableName() string { return "entity_relationship" }
