package models

import (
	"time"

	"gorm.io/gorm"
)

type JK string
type Role string

const (
	L     JK   = "L"
	P     JK   = "P"
	SU    Role = "SU"
	Admin Role = "Admin"
)

type User struct {
	ID        int32  `gorm:"primaryKey;type:int4;autoIncrement" json:"id"`
	Username  string `gorm:"type:varchar(30);unique;not null" json:"username"`
	Name      string `gorm:"type:varchar(50);not null" json:"name"`
	JK        JK     `gorm:"type:varchar(1) check (jk in ('L','P'));default:'L'"`
	Password  string `gorm:"type:varchar(255);not null" json:"password"`
	Role      Role   `gorm:"type:varchar(12) check (role in ('SU','Admin'));default:'SU'"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// TableName override default table name
func (User) TableName() string {
	return "users"
}
