package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Database	DatabaseConfig
	Server   ServerConfig
	App      AppConfig
}

type DatabaseConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
}

type ServerConfig struct {
	Port            string
	ShutdownTimeout time.Duration
}

type AppConfig struct {
	Name        string
	Environment string
	LogLevel    string
	Debug       bool
}

func Load(envFile string) (cfg *Config, err error){
	if loadErr := godotenv.Load(envFile); loadErr != nil{
		return nil, fmt.Errorf("failed to load env file %s: %w", envFile, loadErr)
	}

	cfg = &Config{
		Database: DatabaseConfig{
			Host: getEnv("DB_HOST","localhost"),
			Port: getEnv("DB_PORT","5432"),
			User: getEnv("DB_USER","postgres"),
			Name: getEnv("DB_NAME","prueba"),
			Password: getEnv("DB_PASSWORD","12345"),
		},
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT","9090"),
			ShutdownTimeout: getEnvAsDuration("SERVER_SHUTDOWN_TIMEOUT", 30*time.Second),
		},
		App: AppConfig{
			Name:        getEnv("APP_NAME", "bus-app"),
			Environment: getEnv("APP_ENV", "development"),
			LogLevel:    getEnv("LOG_LEVEL", "info"),
			Debug:       getEnvAsBool("DEBUG", false),
		},
	}

	return cfg, nil
}

func getEnv(key string, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := time.ParseDuration(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}

func(c *Config) DatabaseDSN() string{
	return fmt.Sprintf("host=%s port=%s user=%s dbname=%s password=%s sslmode=disable",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Name,
		c.Database.Password,
	)
}
