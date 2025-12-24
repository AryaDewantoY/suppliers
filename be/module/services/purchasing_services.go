package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"suplier/dto"
	"suplier/entities"
	"suplier/module/repositories"

	"gorm.io/gorm"
)

type PurchasingService struct {
	db           *gorm.DB
	itemRepo     repositories.ItemRepository
	supplierRepo repositories.SupplierRepository
}

func NewPurchasingService(
	db *gorm.DB,
	itemRepo repositories.ItemRepository,
	supplierRepo repositories.SupplierRepository,
) *PurchasingService {
	return &PurchasingService{
		db:           db,
		itemRepo:     itemRepo,
		supplierRepo: supplierRepo,
	}
}

func (s *PurchasingService) Create(userID uint, req dto.CreatePurchasingRequest) error {
	if _, err := s.supplierRepo.FindByID(req.SupplierID); err != nil {
		return errors.New("supplier not found")
	}

	var grandTotal int64
	itemCache := make(map[uint]*entities.Item)

	for _, itemReq := range req.Items {
		item, err := s.itemRepo.FindByID(itemReq.ItemID)
		if err != nil {
			return errors.New("item not found")
		}

		if itemReq.Qty <= 0 {
			return errors.New("qty must be greater than 0")
		}

		subTotal := int64(item.Price) * int64(itemReq.Qty)
		grandTotal += subTotal

		itemCache[item.ID] = item
	}

	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	purchRepo := repositories.NewPurchasingRepository(tx)

	purchasing := entities.Purchasing{
		Date:       time.Now(),
		SupplierID: req.SupplierID,
		UserID:     userID,
		GrandTotal: grandTotal,
	}

	if err := purchRepo.Create(&purchasing); err != nil {
		tx.Rollback()
		return err
	}

	for _, itemReq := range req.Items {
		item := itemCache[itemReq.ItemID]

		subTotal := int64(item.Price) * int64(itemReq.Qty)

		detail := entities.PurchasingDetail{
			PurchasingID: purchasing.ID,
			ItemID:       item.ID,
			Qty:          itemReq.Qty,
			SubTotal:     subTotal,
		}

		if err := purchRepo.CreateDetail(&detail); err != nil {
			tx.Rollback()
			return err
		}

		newStock := item.Stock + itemReq.Qty
		if err := purchRepo.UpdateItemStock(item.ID, newStock); err != nil {
			tx.Rollback()
			return err
		}
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}

	go s.sendWebhook(purchasing, req)

	return nil
}

func (s *PurchasingService) sendWebhook(purch entities.Purchasing, req dto.CreatePurchasingRequest) {
	payload := dto.PurchasingWebhookPayload{
		PurchasingID: purch.ID,
		SupplierID:   purch.SupplierID,
		UserID:       purch.UserID,
		GrandTotal:   purch.GrandTotal,
	}

	for _, item := range req.Items {
		payload.Items = append(payload.Items, dto.Item{
			ItemID:   item.ItemID,
			Qty:      item.Qty,
			SubTotal: int64(item.Qty),
		})
	}

	body, _ := json.Marshal(payload)

	http.Post(
		"https://webhook.site/9abf5367-2f37-49cd-a3e6-8ec4e2577b16",
		"application/json",
		bytes.NewBuffer(body),
	)
}
