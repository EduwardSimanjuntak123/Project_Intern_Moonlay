package models

import (
	"time"

	"gorm.io/gorm"
)

type Task struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Title       string         `gorm:"type:text;not null" json:"title"`
	Description string         `gorm:"type:text;not null" json:"description"`
	Status      string         `gorm:"type:text;not null;default:pending" json:"status"`
	Deadline    time.Time      `gorm:"type:date;not null" json:"deadline"`
	AsignID     *uint          `gorm:"column:asign_id;index" json:"asign_id,omitempty"`
	AssignedTo  *User          `gorm:"foreignKey:AsignID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"assigned_user,omitempty"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
