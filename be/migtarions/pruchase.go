package migrations

import "time"

type Purchasing struct {
	ID         uint      `gorm:"primaryKey"`
	Date       time.Time `gorm:"autoCreateTime"`
	SupplierID uint      `gorm:"not null"`
	UserID     uint      `gorm:"not null"`
	GrandTotal int64     `gorm:"not null"`

	CreatedAt time.Time
}

func (Purchasing) TableName() string {
	return "purchasings"
}
