package seeder

import "gorm.io/gorm"

func RunSeeder(db *gorm.DB) {
	SeedUsers(db)
	SeedSuppliers(db)
	SeedItems(db)
	SeedPurchasing(db)
	SeedPurchasingDetails(db)
}
