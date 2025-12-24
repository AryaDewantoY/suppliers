package main

import (
	"context"
	"embed"
	"log"

	"encoding/json"
	"suplier/configs"
	"suplier/enums"
	"suplier/module/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/knadh/koanf/parsers/dotenv"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var embedFS embed.FS

func main() {
	conf := koanf.New(".")
	if err := conf.Load(file.Provider(".env"), dotenv.Parser()); err != nil {
		log.Fatalf("error loading .env file: %v", err)
	}

	config := new(configs.EnvConfig)
	if err := conf.UnmarshalWithConf("", &config, koanf.UnmarshalConf{FlatPaths: false}); err != nil {
		log.Fatalf("failed to read .env file: %v", err)
	}

	gdb, err := gorm.Open(mysql.Open(config.GetGormAddress()), &gorm.Config{
		TranslateError: true,
		NamingStrategy: schema.NamingStrategy{
			TablePrefix: "",
		},
	})
	if err != nil {
		log.Fatalf("failed connect to database with error: %v", err)
	}

	logfile, err := enums.NewLogger(config.ServerLog)
	if err != nil {
		log.Fatalf("failed open logfile with error: %v", err)
	}

	// Run Migrations and Seeders Open Command if needed
	// seeder.RunSeeder(gdb)
	// migrations.Migrate(gdb)

	ctx := context.WithValue(context.Background(), enums.ConfigCtxKey, config)
	ctx = context.WithValue(ctx, enums.GormCtxKey, gdb)
	ctx = context.WithValue(ctx, enums.LoggerCtxKey, logfile)
	ctx = context.WithValue(ctx, enums.SmtpCtxKey, "")
	ctx = context.WithValue(ctx, enums.EmbedFSCtxKey, embedFS)

	app := fiber.New(fiber.Config{
		ProxyHeader: fiber.HeaderXForwardedFor,
		AppName:     "Suplier Service",
		JSONEncoder: json.Marshal,
		JSONDecoder: json.Unmarshal,
	})

	app.Use(logger.New())

	app.Static("/", "./fe")

	// API ROUTES
	routes.UseV1Router(ctx, app)

	if err := app.Listen(config.GetListenAddress()); err != nil {
		log.Fatalf("failed run service: %v", err)
	}

}
