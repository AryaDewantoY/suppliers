package controllers

import (
	"context"

	"suplier/dto"
	"suplier/enums"
	"suplier/module/repositories"
	"suplier/module/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type PurchasingController struct {
	service *services.PurchasingService
}

func NewPurchasingController(ctx context.Context) *PurchasingController {
	db := ctx.Value(enums.GormCtxKey).(*gorm.DB)

	itemRepo := repositories.NewItemRepository(db)
	supplierRepo := repositories.NewSupplierRepository(db)

	return &PurchasingController{
		service: services.NewPurchasingService(db, itemRepo, supplierRepo),
	}
}

func (c *PurchasingController) Create(ctx *fiber.Ctx) error {
	var req dto.CreatePurchasingRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	userIDRaw := ctx.Locals("user_id")
	if userIDRaw == nil {
		return ctx.Status(401).JSON(fiber.Map{
			"message": "unauthorized (missing user)",
		})
	}

	var userID uint
	switch v := userIDRaw.(type) {
	case uint:
		userID = v
	case int:
		userID = uint(v)
	case float64:
		userID = uint(v)
	default:
		return ctx.Status(401).JSON(fiber.Map{
			"message": "unauthorized (invalid user type)",
		})
	}

	if err := c.service.Create(userID, req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return ctx.Status(201).JSON(fiber.Map{
		"message": "purchasing created successfully",
	})
}
