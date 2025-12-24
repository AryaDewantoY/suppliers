package entities

import "time"

type Purchasing struct {
	ID         uint      `gorm:"primaryKey"`
	Date       time.Time `gorm:"autoCreateTime"`
	SupplierID uint      `gorm:"not null"`
	UserID     uint      `gorm:"not null"`
	GrandTotal int64     `gorm:"not null"`

	Supplier Supplier           `gorm:"foreignKey:SupplierID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	User     User               `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Details  []PurchasingDetail `gorm:"foreignKey:PurchasingID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`

	CreatedAt time.Time
}
