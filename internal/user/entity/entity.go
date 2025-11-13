package entity

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        int32
	Username  string
	Name      string
	JK        string
	Password  string
	Role      string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt
	// CreatedAt string
	// UpdatedAt string
	// DeletedAt string
}
