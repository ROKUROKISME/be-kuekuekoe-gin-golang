package entity

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

type Cake struct {
	ID         int32
	CategoryID int32
	Name       string
	Price      int
	Stock      int16
	Image      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt

	Category Category `gorm:"foreignKey:CategoryID;references:ID"`
}
