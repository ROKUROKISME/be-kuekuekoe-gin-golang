package models

type OrderDetail struct {
	ID       int32 `gorm:"primaryKey;autoIncrement"`
	OrderID  int32 `gorm:"not null"`
	CakeID   int32 `gorm:"not null"`
	Quantity int16 `gorm:"type:smallint;default:0" json:"qty"`
	Price    int   `gorm:"default:0" json:"price"`

	// Relasi
	Order Order `gorm:"foreignKey:OrderID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"orders"`
	Cakes Cakes `gorm:"foreignKey:CakeID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"cakes"`
}

// TableName override default table name
func (OrderDetail) TableName() string {
	return "orders_detail"
}
