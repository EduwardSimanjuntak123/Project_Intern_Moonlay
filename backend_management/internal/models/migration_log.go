package models

import (
	"time"

	"gorm.io/gorm"
)

type MigrationLog struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"type:text;not null" json:"name"`
	Status    string         `gorm:"type:text;not null" json:"status"`
	Detail    string         `gorm:"type:text;not null" json:"detail"`
	AppliedAt time.Time      `gorm:"autoCreateTime" json:"applied_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
