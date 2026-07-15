package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Nama      string         `gorm:"type:text;not null" json:"nama"`
	Email     string         `gorm:"type:text;not null;uniqueIndex" json:"email"`
	Password  string         `gorm:"type:text;not null" json:"-"`
	Tasks     []Task         `gorm:"foreignKey:AsignID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"tasks,omitempty"`
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
