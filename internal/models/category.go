package models

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	ID        int32  `gorm:"primaryKey;type:int4;autoIncrement" json:"id"`
	Name      string `gorm:"type:varchar(30);not null" json:"name"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	// One-to-Many → relasi ke Cakes
	Cakes []Cakes `gorm:"foreignKey:CategoryID;references:ID" json:"cakes"`
}

// TableName override default table name
func (Category) TableName() string {
	return "categories"
}
