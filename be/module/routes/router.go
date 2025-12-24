package routes

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func UseV1Router(ctx context.Context, r fiber.Router) {
	v1 := r.Group("/api/v1")

	v1.Use(cors.New(cors.Config{
		AllowOrigins:  "*",
		AllowHeaders:  "Origin, Content-Type, Accept, Authorization, Referer",
		ExposeHeaders: "Authorization",
	}))

	UseStaticRouter(ctx, v1)
	UseAuthRouter(ctx, v1)
}

func UseAuthRouter(ctx context.Context, r fiber.Router) {
	UserRouter(ctx, r)
	ItemsRouter(ctx, r)
	SuplierRouter(ctx, r)
	PurchasingRouter(ctx, r)
}
