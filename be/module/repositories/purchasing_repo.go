package repositories

import (
	"suplier/entities"

	"gorm.io/gorm"
)

type PurchasingRepository interface {
	Create(p *entities.Purchasing) error
	CreateDetail(d *entities.PurchasingDetail) error
	UpdateItemStock(itemID uint, newStock int) error
}

type purchasingRepository struct {
	db *gorm.DB
}

func NewPurchasingRepository(db *gorm.DB) PurchasingRepository {
	return &purchasingRepository{db: db}
}

func (r *purchasingRepository) Create(p *entities.Purchasing) error {
	return r.db.Create(p).Error
}

func (r *purchasingRepository) CreateDetail(d *entities.PurchasingDetail) error {
	return r.db.Create(d).Error
}

func (r *purchasingRepository) UpdateItemStock(itemID uint, newStock int) error {
	return r.db.Model(&entities.Item{}).
		Where("id = ?", itemID).
		Update("stock", newStock).Error
}
