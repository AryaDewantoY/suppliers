package seeder

import (
	"errors"
	"log"
	"suplier/entities"
	"time"

	"gorm.io/gorm"
)

func SeedItems(db *gorm.DB) error {
	items := []entities.Item{
		{Name: "Laptop Lenovo", Stock: 10, Price: 12000000},
		{Name: "Mouse Logitech", Stock: 50, Price: 250000},
		{Name: "Keyboard Mechanical", Stock: 30, Price: 750000},
	}

	for _, i := range items {
		var existing entities.Item
		if err := db.Where("name = ?", i.Name).First(&existing).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				i.CreatedAt = time.Now()
				i.UpdatedAt = time.Now()

				if err := db.Create(&i).Error; err != nil {
					return err
				}
				log.Printf("✅ Item %s created", i.Name)
			} else {
				return err
			}
		} else {
			log.Printf("ℹ️ Item %s already exists, skipping", i.Name)
		}
	}

	return nil
}
