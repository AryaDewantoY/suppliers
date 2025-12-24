package repositories

import (
	"fmt"
	"suplier/entities"

	"gorm.io/gorm"
)

type itemRepository struct {
	db *gorm.DB
}

type ItemRepository interface {
	Create(item *entities.Item) error
	FindAll() ([]entities.Item, error)
	FindByID(id uint) (*entities.Item, error)
	Update(item *entities.Item) error
	Delete(id uint) error
}

func NewItemRepository(db *gorm.DB) ItemRepository {
	return &itemRepository{db: db}
}

func (r *itemRepository) Create(item *entities.Item) error {
	if err := r.db.Create(item).Error; err != nil {
		return err
	}
	return nil
}

func (r *itemRepository) FindAll() ([]entities.Item, error) {
	var items []entities.Item
	err := r.db.Find(&items).Error
	fmt.Println("DEBUG ITEMS FOUND:", items, "ERR:", err)
	return items, err
}

func (r *itemRepository) FindByID(id uint) (*entities.Item, error) {
	var item entities.Item
	err := r.db.First(&item, id).Error
	return &item, err
}

func (r *itemRepository) Update(item *entities.Item) error {
	return r.db.Save(item).Error
}

func (r *itemRepository) Delete(id uint) error {
	return r.db.Delete(&entities.Item{}, id).Error
}
