package services

import (
	"context"
	"suplier/configs"
	"suplier/dto"
	"suplier/entities"
	"suplier/enums"
	"suplier/module/repositories"

	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type ItemService struct {
	DB     *gorm.DB
	Config *configs.EnvConfig
	Log    *zerolog.Logger
	Repo   repositories.ItemRepository
}

func NewItemService(ctx context.Context, db *gorm.DB) *ItemService {

	return &ItemService{
		DB:     db,
		Repo:   repositories.NewItemRepository(db),
		Config: ctx.Value(enums.ConfigCtxKey).(*configs.EnvConfig),
		Log:    ctx.Value(enums.LoggerCtxKey).(*zerolog.Logger),
	}
}

func (s *ItemService) Create(req dto.ItemRequest) error {
	item := &entities.Item{
		Name:  req.Name,
		Stock: req.Stock,
		Price: req.Price,
	}
	return s.Repo.Create(item)
}

func (s *ItemService) List() ([]entities.Item, error) {
	items, err := s.Repo.FindAll()
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []entities.Item{}
	}
	return items, nil
}

func (s *ItemService) Update(id uint, req dto.ItemRequest) (*entities.Item, error) {

	item, err := s.Repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		item.Name = req.Name
	}
	if req.Stock >= 0 {
		item.Stock = req.Stock
	}
	if req.Price >= 0 {
		item.Price = req.Price
	}

	if err := s.Repo.Update(item); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *ItemService) Delete(id uint) error {
	return s.Repo.Delete(id)
}
