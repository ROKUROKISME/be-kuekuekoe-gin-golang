package models

import (
	"time"

	"gorm.io/gorm"
)

type Customer struct {
	ID        int32  `gorm:"primaryKey;type:int4;autoIncrement" json:"id"`
	Username  string `gorm:"type:varchar(30);unique;not null" json:"username"`
	Name      string `gorm:"type:varchar(50);not null" json:"name"`
	JK        JK     `gorm:"type:varchar(1) check (jk in ('L','P'));default:'L'"`
	Email     string `gorm:"size:100;unique" json:"email"`
	Phone     string `gorm:"size:14" json:"phone"`
	Password  string `gorm:"type:varchar(255);not null" json:"password"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	// One-to-Many → Orders
	Orders []Order `gorm:"foreignKey:CustomerID;references:ID" json:"orders"`
}

// TableName override default table name
func (Customer) TableName() string {
	return "customers"
}
