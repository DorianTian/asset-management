package model

import "time"

type TagUsage struct {
	ID            string    `json:"id" gorm:"primaryKey;size:36"`
	TagFQNHash    string    `json:"tag_fqn_hash" gorm:"size:64;uniqueIndex:uk_tag_entity;not null"`
	EntityFQNHash string    `json:"entity_fqn_hash" gorm:"size:64;index:idx_entity_fqn_hash;not null"`
	LabelType     string    `json:"label_type" gorm:"size:32;not null;default:Manual"`
	State         string    `json:"state" gorm:"size:32;not null;default:Confirmed"`
	Source        *string   `json:"source,omitempty" gorm:"size:64"`
	CreatedAt     time.Time `json:"created_at"`
}

func (TagUsage) TableName() string { return "tag_usage" }
