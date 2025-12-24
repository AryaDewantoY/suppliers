package routes

import (
	"context"
	"suplier/configs"
	"suplier/enums"
	"suplier/module/controllers"
	"suplier/module/middlewares"

	"github.com/gofiber/fiber/v2"
)

func UserRouter(ctx context.Context, r fiber.Router) {
	ctrl := controllers.NewUserController(ctx)

	r.Post("/user/register", ctrl.RegisterUser)
	r.Post("/user/login", ctrl.Authentication)
}

func ItemsRouter(ctx context.Context, r fiber.Router) {
	config := ctx.Value(enums.ConfigCtxKey).(*configs.EnvConfig)
	auth := middlewares.NewRBACMiddleware(config.JWTSecret, config.JWTDureation)
	ctrl := controllers.NewItemController(ctx)

	r.Post("/items", auth.AllowUser(), ctrl.Create)
	r.Get("/items", auth.AllowUser(), ctrl.List)
	r.Put("/items/:id", auth.AllowUser(), ctrl.Update)
	r.Delete("/items/:id", auth.AllowUser(), ctrl.Delete)
}

func SuplierRouter(ctx context.Context, r fiber.Router) {
	config := ctx.Value(enums.ConfigCtxKey).(*configs.EnvConfig)
	auth := middlewares.NewRBACMiddleware(config.JWTSecret, config.JWTDureation)
	ctrl := controllers.NewSuplierController(ctx)

	r.Post("/supliers", auth.AllowUser(), ctrl.Create)
	r.Get("/supliers", auth.AllowUser(), ctrl.List)
	r.Put("/supliers/:id", auth.AllowUser(), ctrl.Update)
	r.Delete("/supliers/:id", auth.AllowUser(), ctrl.Delete)
}

func PurchasingRouter(ctx context.Context, r fiber.Router) {
	config := ctx.Value(enums.ConfigCtxKey).(*configs.EnvConfig)
	auth := middlewares.NewRBACMiddleware(config.JWTSecret, config.JWTDureation)
	ctrl := controllers.NewPurchasingController(ctx)

	r.Post("/purchasing", auth.AllowUser(), ctrl.Create)
}
