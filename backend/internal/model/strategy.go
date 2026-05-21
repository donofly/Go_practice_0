package model

import (
	"time"

	"gorm.io/gorm"
)

//for 交易員的交易策略
type Strategy struct {
	ID          uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      uint64         `gorm:"not null;index" json:"user_id"`
	Name        string         `gorm:"type:varchar(100);not null" json:"name"`
	Symbol      string         `gorm:"type:varchar(20);not null" json:"symbol"`
	Status      string         `gorm:"type:varchar(20);default:'inactive';not null" json:"status"` 
	Description string         `gorm:"type:varchar(500)" json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"` // for soft delete
}