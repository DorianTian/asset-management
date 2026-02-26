package model

import (
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

type Entity struct {
	ID          string         `json:"id" gorm:"primaryKey;size:36"`
	FQN         string         `json:"fqn" gorm:"size:512;not null"`
	FQNHash     string         `json:"fqn_hash" gorm:"size:64;uniqueIndex:uk_fqn_hash;not null"`
	EntityType  string         `json:"entity_type" gorm:"size:64;index:idx_entity_type;not null"`
	Name        string         `json:"name" gorm:"size:256;not null"`
	DisplayName *string        `json:"display_name,omitempty" gorm:"size:256"`
	Description *string        `json:"description,omitempty" gorm:"type:text"`
	JSON        JSONMap        `json:"json,omitempty" gorm:"type:json;serializer:json"`
	Owner       *string        `json:"owner,omitempty" gorm:"size:256"`
	Version     float64        `json:"version" gorm:"type:decimal(8,2);not null;default:0.10"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   sql.NullInt64  `json:"deleted_at,omitempty" gorm:"index:idx_deleted_at"`
}

func (Entity) TableName() string { return "entity" }

// JSONMap is a map that implements sql Scanner/Valuer for JSON column
type JSONMap map[string]interface{}

func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	b, err := json.Marshal(j)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("unsupported type: %T", value)
	}
	return json.Unmarshal(bytes, j)
}

func HashFQN(fqn string) string {
	h := sha256.Sum256([]byte(fqn))
	return fmt.Sprintf("%x", h)
}

type EntityListRequest struct {
	EntityType string `form:"type"`
	Page       int    `form:"page,default=1"`
	Size       int    `form:"size,default=20"`
}
