package model

import (
	"database/sql"
	"time"
)

type Category struct {
	ID            string        `json:"id" gorm:"primaryKey;size:36"`
	CategoryType  string        `json:"category_type" gorm:"size:32;index:idx_category_type;not null"`
	FQN           string        `json:"fqn" gorm:"size:512;not null"`
	FQNHash       string        `json:"fqn_hash" gorm:"size:64;uniqueIndex:uk_fqn_hash;not null"`
	Name          string        `json:"name" gorm:"size:256;not null"`
	DisplayName   *string       `json:"display_name,omitempty" gorm:"size:256"`
	Description   *string       `json:"description,omitempty" gorm:"type:text"`
	ParentFQNHash *string       `json:"parent_fqn_hash,omitempty" gorm:"size:64;index:idx_parent_fqn_hash"`
	JSON          JSONMap       `json:"json,omitempty" gorm:"type:json;serializer:json"`
	Version       float64       `json:"version" gorm:"type:decimal(8,2);not null;default:0.10"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
	DeletedAt     sql.NullInt64 `json:"deleted_at,omitempty" gorm:"index:idx_deleted_at"`
	Children      []Category    `json:"children,omitempty" gorm:"-"`
}

func (Category) TableName() string { return "category" }
