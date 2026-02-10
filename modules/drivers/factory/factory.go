package factory

import (
	"github.com/elojosdearroz/api-bus/modules/drivers"
	"github.com/elojosdearroz/api-bus/modules/drivers/internal/adapter/controller"
	"github.com/elojosdearroz/api-bus/modules/drivers/internal/adapter/repository"
	"github.com/elojosdearroz/api-bus/modules/drivers/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ModuleConfig struct {
	DB *gorm.DB
}

func NewModule(config ModuleConfig) *drivers.Module {
	driverRepo := repository.NewDriverRepository(config.DB)
	driverService := service.NewDriverService(driverRepo)

	return &drivers.Module{
		Service: driverService,
		RegisterController: func(r *gin.RouterGroup) {
			controller.NewDriverController(r, driverService)
		},
	}
}