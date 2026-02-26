package model

import "time"

type CategoryUsage struct {
	ID              string    `json:"id" gorm:"primaryKey;size:36"`
	CategoryFQNHash string    `json:"category_fqn_hash" gorm:"size:64;uniqueIndex:uk_category_entity;not null"`
	EntityFQNHash   string    `json:"entity_fqn_hash" gorm:"size:64;index:idx_entity_fqn_hash;not null"`
	CreatedAt       time.Time `json:"created_at"`
}

func (CategoryUsage) TableName() string { return "category_usage" }
