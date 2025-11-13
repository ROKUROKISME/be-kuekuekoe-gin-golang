package models

import (
	"time"

	"gorm.io/gorm"
)

type OrderStatus string
type PaymentMethod string

const (
	StatusPending   OrderStatus = "pending"
	StatusPaid      OrderStatus = "paid"
	StatusShipped   OrderStatus = "shipped"
	StatusCancalled OrderStatus = "cancalled"

	PaymentCash     PaymentMethod = "cash"
	PaymentTransfer PaymentMethod = "transfer"
	PaymentQris     PaymentMethod = "qris"
)

type Order struct {
	ID            int32         `gorm:"primaryKey;type:int4;autoIncrement" json:"id"`
	Invoice       string        `gorm:"type:varchar(30);unique;not null" json:"invoice"` //unique key
	CustomerID    int32         `gorm:"not null" json:"customerId"`                      // foreign key
	Total         int           `gorm:"default:0" json:"total"`
	OrderDate     time.Time     `gorm:"not null;default:CURRENT_TIMESTAMP" json:"order_date"`
	Status        OrderStatus   `gorm:"type:varchar(20) check (status in ('pending','paid', 'shipped', 'cancalled'));default:'pending'" json:"status"`
	PaymentMethod PaymentMethod `gorm:"type:varchar(20) check (payment_method in ('cash','transfer', 'qris'));default:'transfer'" json:"payment_method"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	// relasi
	Customer Customer `gorm:"foreignKey:CustomerID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"customer"`
}

// TableName override default table name
func (Order) TableName() string {
	return "orders"
}
