package migrations

type PurchasingDetail struct {
	ID           uint  `gorm:"primaryKey"`
	PurchasingID uint  `gorm:"not null"`
	ItemID       uint  `gorm:"not null"`
	Qty          int   `gorm:"not null"`
	SubTotal     int64 `gorm:"not null"`
}

func (PurchasingDetail) TableName() string {
	return "purchasing_details"
}
