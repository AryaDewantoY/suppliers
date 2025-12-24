package controllers

import (
	"context"
	"strconv"
	"suplier/dto"
	"suplier/entities"
	"suplier/enums"
	"suplier/module/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type SuplierController struct {
	Service *services.SupplierService
}

func NewSuplierController(ctx context.Context) *SuplierController {
	db := ctx.Value(enums.GormCtxKey).(*gorm.DB)

	return &SuplierController{
		Service: services.NewSuplierService(ctx, db),
	}
}

func (c *SuplierController) Create(ctx *fiber.Ctx) error {
	var req dto.SupplierRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	if err := c.Service.Create(req); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Item created successfully",
	})
}

func (c *SuplierController) List(ctx *fiber.Ctx) error {
	data, err := c.Service.List()
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"body":   nil,
			"detail": err.Error(),
			"status": fiber.Map{
				"code":    500,
				"message": "Failed",
			},
		})
	}

	if data == nil {
		data = []entities.Supplier{}
	}

	return ctx.JSON(fiber.Map{
		"body":   data,
		"detail": nil,
		"status": fiber.Map{
			"code":    200,
			"message": "Success",
		},
	})
}

func (c *SuplierController) Update(ctx *fiber.Ctx) error {
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"body":   nil,
			"detail": "Invalid ID",
			"status": fiber.Map{"code": 400, "message": "Bad Request"},
		})
	}

	var req dto.SupplierRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"body":   nil,
			"detail": err.Error(),
			"status": fiber.Map{"code": 400, "message": "Bad Request"},
		})
	}

	item, err := c.Service.Update(uint(id), req)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"body":   nil,
			"detail": err.Error(),
			"status": fiber.Map{"code": 500, "message": "Failed"},
		})
	}

	return ctx.JSON(fiber.Map{
		"body":   item,
		"detail": nil,
		"status": fiber.Map{"code": 200, "message": "Success"},
	})
}

func (c *SuplierController) Delete(ctx *fiber.Ctx) error {
	idParam := ctx.Params("id")
	if idParam == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "missing item id",
		})
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid item id",
		})
	}

	err = c.Service.Delete(uint(id))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "item deleted",
	})
}
