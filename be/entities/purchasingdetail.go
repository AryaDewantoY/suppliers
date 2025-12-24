package entities

type PurchasingDetail struct {
	ID           uint  `gorm:"primaryKey"`
	PurchasingID uint  `gorm:"not null"`
	ItemID       uint  `gorm:"not null"`
	Qty          int   `gorm:"not null"`
	SubTotal     int64 `gorm:"not null"`

	Item Item `gorm:"foreignKey:ItemID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}
