package repositories

import (
	"suplier/entities"

	"gorm.io/gorm"
)

type SupplierRepository interface {
	Create(supplier *entities.Supplier) error
	FindAll() ([]entities.Supplier, error)
	FindByID(id uint) (*entities.Supplier, error)
	Update(supplier *entities.Supplier) error
	Delete(id uint) error
}

type supplierRepository struct {
	db *gorm.DB
}

func NewSupplierRepository(db *gorm.DB) SupplierRepository {
	return &supplierRepository{db: db}
}

func (r *supplierRepository) Create(supplier *entities.Supplier) error {
	return r.db.Create(supplier).Error
}

func (r *supplierRepository) FindAll() ([]entities.Supplier, error) {
	var suppliers []entities.Supplier
	err := r.db.Find(&suppliers).Error
	return suppliers, err
}

func (r *supplierRepository) FindByID(id uint) (*entities.Supplier, error) {
	var supplier entities.Supplier
	err := r.db.First(&supplier, id).Error
	if err != nil {
		return nil, err
	}
	return &supplier, nil
}

func (r *supplierRepository) Update(supplier *entities.Supplier) error {
	return r.db.Save(supplier).Error
}

func (r *supplierRepository) Delete(id uint) error {
	return r.db.Delete(&entities.Supplier{}, id).Error
}
