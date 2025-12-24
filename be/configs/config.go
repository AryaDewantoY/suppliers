package configs

import (
	"fmt"
	"time"
)

type EnvConfig struct {
	DBUser string `koanf:"DB_USER"`
	DBPass string `koanf:"DB_PASS"`
	DBName string `koanf:"DB_NAME"`
	DBHost string `koanf:"DB_HOST"`
	DBPort int    `koanf:"DB_PORT"`

	JWTSecret    string        `koanf:"JWT_SECRET"`
	JWTDureation time.Duration `koanf:"JWT_DURATION"`

	ServerHost string `koanf:"SERVER_HOST"`
	ServerPort int    `koanf:"SERVER_PORT"`
	ServerLog  string `koanf:"SERVER_LOG"`
	ServerDir  string `koanf:"SERVER_DIR"`
}

func (c EnvConfig) GetGormAddress() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser,
		c.DBPass,
		c.DBHost,
		c.DBPort,
		c.DBName,
	)
}

func (c EnvConfig) GetListenAddress() string {
	return fmt.Sprintf("%s:%d", c.ServerHost, c.ServerPort)
}
