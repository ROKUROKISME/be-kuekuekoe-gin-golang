package entity

import (
	"time"

	"gorm.io/gorm"
)

type Customer struct {
	ID        int32
	Username  string
	Name      string
	JK        string
	Email     string
	Phone     string
	Password  string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt
}
