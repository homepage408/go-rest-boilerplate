package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"

	duration "github.com/homepage408/go-rest-boilerplate/pkg/duration"
	helper "github.com/homepage408/go-rest-boilerplate/pkg/helper"
	"github.com/joho/godotenv"
)

type ServerConfig struct {
	Host    string `mapstructure:"host"`
	Port    int    `mapstructure:"port"`
	AppName string
}

type PostgresConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	DBName       string `mapstructure:"dbname"`
	MaxOpenConns int
	MaxIdleConns int
	URI          string
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	URL      string `mapstructure:"url"`
}

type RabbitMQConfig struct {
	URL string `mapstructure:"url"`
}

type TokenConfig struct {
	JWTSecret        string
	JWTExpiry        time.Duration
	JWTRefreshExpiry time.Duration
}

type Config struct {
	LogLevel          string
	Server            ServerConfig
	Database          PostgresConfig
	RabbitMq          RabbitMQConfig
	Redis             RedisConfig
	Token             TokenConfig
	RateLimit         int
	RateLimitInterval time.Duration
}

func Load() (*Config, error) {

	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env:", err)
	}

	cfg := &Config{}

	cfg.LogLevel = os.Getenv("LOG_LEVEL")
	if cfg.LogLevel == "" {
		cfg.LogLevel = "info"
	}

	// database
	cfg.Database.URI = os.Getenv("DATABASE_URL")

	if cfg.Database.URI != "" {
		if _, err := url.Parse(cfg.Database.URI); err != nil {
			return cfg, fmt.Errorf("'DATABASE_URL' tidak valid: %w", err)
		}
	}

	if cfg.Database.Host, err = helper.RequireEnv("DATABASE_HOST"); err != nil {
		return cfg, err
	}
	if cfg.Database.DBName, err = helper.RequireEnv("DATABASE_NAME"); err != nil {
		return cfg, err
	}
	if cfg.Database.User, err = helper.RequireEnv("DATABASE_USER"); err != nil {
		return cfg, err
	}
	if cfg.Database.Password, err = helper.RequireEnv("DATABASE_PASSWORD"); err != nil {
		return cfg, err
	}

	portStr, err := helper.RequireEnv("DATABASE_PORT")
	if err != nil {
		return cfg, err
	}
	dbPort, err := strconv.Atoi(portStr)
	if err != nil {
		return cfg, fmt.Errorf("'DATABASE_PORT' (%q) bukan angka valid: %w", portStr, err)
	}
	if dbPort < 1 || dbPort > 65535 {
		return cfg, fmt.Errorf("'DATABASE_PORT' (%d) di luar range 1-65535", dbPort)
	}
	cfg.Database.Port = dbPort

	cfg.Database.MaxOpenConns, err = helper.ParseIntEnv("DATABASE_MAX_OPEN_CONNS", 20)
	if err != nil {
		return cfg, err
	}
	cfg.Database.MaxIdleConns, err = helper.ParseIntEnv("DATABASE_MAX_IDLE_CONNS", 10)
	if err != nil {
		return cfg, err
	}
	if cfg.Database.MaxOpenConns <= 0 {
		return cfg, errors.New("'DATABASE_MAX_OPEN_CONNS' harus lebih dari 0")
	}
	if cfg.Database.MaxIdleConns < 0 {
		return cfg, errors.New("'DATABASE_MAX_IDLE_CONNS' tidak boleh negatif")
	}
	if cfg.Database.MaxIdleConns > cfg.Database.MaxOpenConns {
		return cfg, errors.New("'DATABASE_MAX_IDLE_CONNS' tidak boleh lebih besar dari 'DATABASE_MAX_OPEN_CONNS'")
	}

	// apps
	cfg.Server.AppName = os.Getenv("APP_NAME")
	port, err := strconv.Atoi(os.Getenv("APP_PORT"))
	if err != nil {
		return cfg, errors.New("failed to parse 'PORT': invalid integer format")
	}
	cfg.Server.Port = port

	// token
	cfg.Token.JWTSecret = os.Getenv("JWT_SECRET")
	cfg.Token.JWTExpiry = duration.ParseDuration("JWT_EXPIRY", 15*time.Minute)
	cfg.Token.JWTRefreshExpiry = duration.ParseDuration("JWT_REFRESH_EXPIRY", 168*time.Hour)

	return cfg, nil
}
