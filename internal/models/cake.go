package models

import (
	"time"

	"gorm.io/gorm"
)

type Cakes struct {
	ID         int32  `gorm:"primaryKey;type:int4;autoIncrement" json:"id"`
	CategoryID int32  `gorm:"not null" json:"categoryId"` // foreign key
	Name       string `gorm:"type:varchar(100);not null" json:"name"`
	Price      int    `gorm:"default:0" json:"price"`
	Stock      int16  `gorm:"type:smallint;default:0" json:"stock"`
	Image      string `gorm:"type:varchar(100);not null" json:"image"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt `gorm:"index"`

	// relasi
	Category Category `gorm:"foreignKey:CategoryID;references:ID" json:"category"`
}

// TableName override default table name
func (Cakes) TableName() string {
	return "cakes"
}
