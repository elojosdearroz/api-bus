package factory

import (
	"github.com/elojosdearroz/api-bus/modules/students"
	"github.com/elojosdearroz/api-bus/modules/students/internal/adapter/controller"
	"github.com/elojosdearroz/api-bus/modules/students/internal/adapter/repository"
	"github.com/elojosdearroz/api-bus/modules/students/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ModuleConfig struct{
	DB *gorm.DB
}

func NewModule(config ModuleConfig) *students.Module{
	studentRepo := repository.NewStudentRepository(config.DB)
	studentService := service.NewStudentService(studentRepo)

	return &students.Module{
		Service: studentService,
		RegisterController: func(r *gin.RouterGroup){
			controller.NewStudentController(r, studentService)
		},
	}
}
