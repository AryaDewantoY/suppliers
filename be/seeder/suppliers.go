package seeder

import (
	"errors"
	"log"
	"suplier/entities"
	"time"

	"gorm.io/gorm"
)

func SeedSuppliers(db *gorm.DB) error {
	suppliers := []entities.Supplier{
		{Name: "PT Sumber Makmur", Email: "sumber@makmur.com", Address: "Jakarta"},
		{Name: "CV Jaya Abadi", Email: "jaya@abadi.com", Address: "Bandung"},
	}

	for _, s := range suppliers {
		var existing entities.Supplier
		if err := db.Where("name = ?", s.Name).First(&existing).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				s.CreatedAt = time.Now()
				s.UpdatedAt = time.Now()

				if err := db.Create(&s).Error; err != nil {
					return err
				}
				log.Printf("✅ Supplier %s created", s.Name)
			} else {
				return err
			}
		} else {
			log.Printf("ℹ️ Supplier %s already exists, skipping", s.Name)
		}
	}

	return nil
}
