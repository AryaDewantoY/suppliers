package routes

import (
	"context"
	"suplier/configs"
	"suplier/enums"

	"github.com/gofiber/fiber/v2"
)

func UseStaticRouter(ctx context.Context, r fiber.Router) {
	config := ctx.Value(enums.ConfigCtxKey).(*configs.EnvConfig)

	r.Static("/static", config.ServerDir, fiber.Static{
		ByteRange:     false,
		Browse:        false,
		Download:      false,
		CacheDuration: 3600,
	})
}
