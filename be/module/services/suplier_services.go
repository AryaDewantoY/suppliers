package services

import (
	"context"
	"errors"
	"suplier/configs"
	"suplier/dto"
	"suplier/entities"
	"suplier/module/repositories"

	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type SupplierService struct {
	Repo   repositories.SupplierRepository
	DB     *gorm.DB
	Config *configs.EnvConfig
	Log    *zerolog.Logger
}

func NewSuplierService(ctx context.Context, db *gorm.DB) *SupplierService {
	return &SupplierService{
		Repo: repositories.NewSupplierRepository(db),
	}
}

func (s *SupplierService) Create(req dto.SupplierRequest) error {
	supplier := entities.Supplier{
		Name:    req.Name,
		Email:   req.Email,
		Address: req.Address,
	}

	return s.Repo.Create(&supplier)
}

func (s *SupplierService) List() ([]entities.Supplier, error) {
	return s.Repo.FindAll()
}

func (s *SupplierService) Update(id uint, req dto.SupplierRequest) (*entities.Supplier, error) {
	supplier, err := s.Repo.FindByID(id)
	if err != nil {
		return nil, errors.New("supplier not found")
	}

	supplier.Name = req.Name
	supplier.Email = req.Email
	supplier.Address = req.Address

	if err := s.Repo.Update(supplier); err != nil {
		return nil, err
	}

	return supplier, nil
}

func (s *SupplierService) Delete(id uint) error {
	_, err := s.Repo.FindByID(id)
	if err != nil {
		return errors.New("supplier not found")
	}

	return s.Repo.Delete(id)
}
