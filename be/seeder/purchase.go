package seeder

import (
	"log"
	"suplier/entities"
	"time"

	"gorm.io/gorm"
)

func SeedPurchasing(db *gorm.DB) error {
	var supplier entities.Supplier
	var user entities.User

	if err := db.First(&supplier).Error; err != nil {
		return err
	}

	if err := db.First(&user).Error; err != nil {
		return err
	}

	var existing entities.Purchasing
	if err := db.First(&existing).Error; err == nil {
		log.Println("ℹ️ Purchasing already exists, skipping")
		return nil
	}

	p := entities.Purchasing{
		Date:       time.Now(),
		SupplierID: supplier.ID,
		UserID:     user.ID,
		GrandTotal: 12750000,
		CreatedAt:  time.Now(),
	}

	if err := db.Create(&p).Error; err != nil {
		return err
	}

	log.Println("✅ Purchasing created")
	return nil
}
