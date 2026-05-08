package config

import (
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	AppEnv          string        `env:"APP_ENV" env-default:"local"`
	HTTPAddr        string        `env:"HTTP_ADDR" env-default:"localhost:8080"`
	DatabaseURL     string        `env:"DATABASE_URL" env-required:"true"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" env-default:"10s"`
}

// Load загружает конфигурацию из .env (если файл есть) или из env-переменных.
func Load() (Config, error) {
	var cfg Config

	if _, err := os.Stat(".env"); err == nil {
		if err = cleanenv.ReadConfig(".env", &cfg); err != nil {
			return Config{}, fmt.Errorf("read .env config: %w", err)
		}
	} else if os.IsNotExist(err) {
		if err = cleanenv.ReadEnv(&cfg); err != nil {
			return Config{}, fmt.Errorf("read environment config: %w", err)
		}
	} else {
		return Config{}, fmt.Errorf("check .env presence: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// Validate проверяет обязательные поля конфигурации.
func (c Config) Validate() error {
	if c.HTTPAddr == "" {
		return fmt.Errorf("http_addr is required")
	}
	if c.DatabaseURL == "" {
		return fmt.Errorf("database_url is required")
	}
	if c.ShutdownTimeout <= 0 {
		return fmt.Errorf("shutdown_timeout must be greater than zero")
	}

	return nil
}

// SafeLogFields возвращает безопасные поля конфига для логирования.
func (c Config) SafeLogFields() []any {
	return []any{
		"app_env", c.AppEnv,
		"http_addr", c.HTTPAddr,
		"database_url", maskDatabaseURL(c.DatabaseURL),
		"shutdown_timeout", c.ShutdownTimeout.String(),
	}
}

// maskDatabaseURL скрывает пароль в DSN перед логированием.
func maskDatabaseURL(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "invalid_database_url"
	}

	if parsed.User != nil {
		username := parsed.User.Username()
		if username != "" {
			parsed.User = url.UserPassword(username, "*****")
		}
	}

	return parsed.String()
}
