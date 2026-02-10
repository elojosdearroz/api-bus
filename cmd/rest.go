package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	driverFactory "github.com/elojosdearroz/api-bus/modules/drivers/factory"
	studentFactory "github.com/elojosdearroz/api-bus/modules/students/factory"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var restCmd = &cobra.Command{
	Use:   "rest",
	Short: "Start the REST API server",
	Long: `Start the REST API server to handle HTTP requests.
	This command initializes the application modules and starts an HTTP server using the Gin framework with graceful shutdown support.
	Example:
	bus-app rest`,
		RunE: runREST,
}

func init() {
	rootCmd.AddCommand(restCmd)
}

func runREST(cmd *cobra.Command, args []string) (err error) {
	db := GetDB()
	cfg := GetConfig()

	log.Info().Msg("Initializing REST API server")

	studentModule := studentFactory.NewModule(studentFactory.ModuleConfig{
		DB: db,
	})

	driverModule := driverFactory.NewModule(driverFactory.ModuleConfig{
		DB: db,
	})

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"mode":   "rest",
			"environment": cfg.App.Environment,
		})
	})

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.Server.Port),
		Handler: r,
	}

	api := r.Group("/api/v1")
	studentModule.RegisterHTTPHandlers(api)
	driverModule.RegisterHTTPHandlers(api)

	go func() {
		log.Info().
			Str("port", cfg.Server.Port).
			Str("health_check", fmt.Sprintf("http://localhost:%s/health", cfg.Server.Port)).
			Str("api_base", fmt.Sprintf("http://localhost:%s/api/v1", cfg.Database.Port)).
			Msg("REST API server started")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down server gracefully")

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Server shutdown failed")
		return err
	}

	log.Info().Msg("Server shutdown complete")
	return nil
}
