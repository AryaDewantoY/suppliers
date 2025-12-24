package entities

import "time"

type Item struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"column:name"`
	Stock     int    `gorm:"column:stock"`
	Price     int64  `gorm:"column:price"`
	CreatedAt time.Time
	UpdatedAt time.Time

	PurchasingDetails []PurchasingDetail `gorm:"foreignKey:ItemID"`
}

func (Item) TableName() string {
	return "items"
}
