package cmd

import (
	"fmt"
	"os"

	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/elojosdearroz/api-bus/modules/drivers"
	"github.com/elojosdearroz/api-bus/modules/students"
	"github.com/elojosdearroz/api-bus/pkg/config"
	"github.com/elojosdearroz/api-bus/pkg/logger"
)

var (
	cfg *config.Config
	db  *gorm.DB
)

var rootCmd = &cobra.Command{
	Use:   "bus-app",
	Short: "bus application with DDD and Hexagonal Architecture",
	Long: `A modular monolith payment application built with Domain-Driven Design (DDD) and Hexagonal Architecture principles.`,
	
	PersistentPreRunE:  initApp,
	PersistentPostRunE: cleanupApp,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal().Err(err).Msg("Application execution failed")
		os.Exit(1)
	}
}

func initApp(cmd *cobra.Command, args []string) (err error) {
	cfg, err = config.Load(".env")
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	logger.Init(logger.Config{
		Level:       cfg.App.LogLevel,
		Environment: cfg.App.Environment,
	})
	
	log.Info().
		Str("app", cfg.Database.Name).
		Str("environment", cfg.App.Environment).
		Str("log_level", cfg.App.LogLevel).
		Msg("Starting application")

	db, err = gorm.Open(postgres.Open(cfg.DatabaseDSN()), &gorm.Config{})

	if err != nil {
		return fmt.Errorf("failed to open database connection: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	db.AutoMigrate(students.Student{},drivers.Driver{})

	return nil
}

func cleanupApp(cmd *cobra.Command, args []string) (err error) {
	if db != nil {
		log.Info().Msg("Closing database connection")
		sqlDB, _ := db.DB()
		return sqlDB.Close()
	}
	return nil
}

func GetDB() *gorm.DB {
	return db
}

func GetConfig() *config.Config {
	return cfg
}
