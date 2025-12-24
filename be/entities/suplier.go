package entities

import "time"

type Supplier struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"not null"`
	Email     string
	Address   string
	CreatedAt time.Time
	UpdatedAt time.Time

	Purchasings []Purchasing `gorm:"foreignKey:SupplierID"`
}

func (Supplier) TableName() string {
	return "suppliers"
}
