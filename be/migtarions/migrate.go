package migrations

import (
	"log"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&User{},
		&Supplier{},
		&Item{},
		&Purchasing{},
		&PurchasingDetail{},
	)

	if err != nil {
		log.Fatal("❌ Migration failed:", err)
	}

	// Kalau ingin FK benar-benar enforce di DB, tambahkan setelah migrate dan bisa buka command nya:

	// 	db.Exec(`
	// ALTER TABLE purchasings
	// ADD CONSTRAINT fk_purchasing_supplier
	// FOREIGN KEY (supplier_id) REFERENCES suppliers(id);

	// ALTER TABLE purchasings
	// ADD CONSTRAINT fk_purchasing_user
	// FOREIGN KEY (user_id) REFERENCES users(id);

	// ALTER TABLE purchasing_details
	// ADD CONSTRAINT fk_detail_purchasing
	// FOREIGN KEY (purchasing_id) REFERENCES purchasings(id)
	// ON DELETE CASCADE;

	// ALTER TABLE purchasing_details
	// ADD CONSTRAINT fk_detail_item
	// FOREIGN KEY (item_id) REFERENCES items(id);
	// `)

	log.Println("✅ Database migrated successfully")
}
