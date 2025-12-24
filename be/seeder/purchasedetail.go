package seeder

import (
	"errors"
	"log"
	"suplier/entities"

	"gorm.io/gorm"
)

func SeedPurchasingDetails(db *gorm.DB) error {
	var purchasing entities.Purchasing
	var laptop entities.Item
	var mouse entities.Item

	if err := db.First(&purchasing).Error; err != nil {
		return err
	}

	db.Where("name = ?", "Laptop Lenovo").First(&laptop)
	db.Where("name = ?", "Mouse Logitech").First(&mouse)

	details := []entities.PurchasingDetail{
		{
			PurchasingID: purchasing.ID,
			ItemID:       laptop.ID,
			Qty:          1,
			SubTotal:     laptop.Price,
		},
		{
			PurchasingID: purchasing.ID,
			ItemID:       mouse.ID,
			Qty:          3,
			SubTotal:     mouse.Price * 3,
		},
	}

	for _, d := range details {
		var existing entities.PurchasingDetail
		if err := db.
			Where("purchasing_id = ? AND item_id = ?", d.PurchasingID, d.ItemID).
			First(&existing).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				if err := db.Create(&d).Error; err != nil {
					return err
				}
				log.Println("✅ Purchasing detail created")
			}
		}
	}

	return nil
}
