package migrations

import "time"

type Item struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"not null"`
	Stock     int    `gorm:"not null"`
	Price     int64  `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Item) TableName() string {
	return "items"
}
