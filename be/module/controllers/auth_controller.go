package controllers

import (
	"context"
	"suplier/dto"
	"suplier/enums"
	"suplier/module/services"
	"suplier/utils"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type authController struct {
	User *services.UserService
}

func NewUserController(ctx context.Context) *authController {
	db := ctx.Value(enums.GormCtxKey).(*gorm.DB)

	return &authController{
		User: services.NewUserService(ctx, db),
	}
}

func (ctrl authController) Authentication(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(utils.APIResponse{
			Status: enums.StatusUnprocessableContent,
		})
	}

	if err := enums.ValidateRequest(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(utils.APIResponse{
			Detail: err,
			Status: enums.StatusBadRequest,
		})
	}

	user, token, status := ctrl.User.Authentication(req)
	if status != nil {
		return c.Status(status.Error.Code).JSON(utils.APIResponse{
			Status: status,
		})
	}

	c.Set(fiber.HeaderAuthorization, token.GetBearer())
	return c.JSON(utils.APIResponse{
		Body:   user,
		Status: enums.StatusSuccess,
	})
}

func (ctrl authController) RegisterUser(c *fiber.Ctx) error {
	var req dto.RegisterRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(utils.APIResponse{
			Status: enums.StatusUnprocessableContent,
		})
	}

	if err := enums.ValidateRequest(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(utils.APIResponse{
			Detail: err,
			Status: enums.StatusBadRequest,
		})
	}

	user, token, status := ctrl.User.RegisterUser(req)
	if status != nil {
		return c.Status(status.Error.Code).JSON(utils.APIResponse{
			Status: status,
		})
	}

	return c.JSON(utils.APIResponse{
		Body: fiber.Map{
			"user":  user,
			"token": token.GetBearer(),
		},
		Status: enums.StatusSuccess,
	})
}
