package controller

import (
	"net/http"

	"github.com/elojosdearroz/api-bus/modules/drivers"
	"github.com/elojosdearroz/api-bus/modules/drivers/internal/adapter/controller/dto"
	"github.com/gin-gonic/gin"
)

type driverController struct {
	driverService drivers.IDriverService
}

func NewDriverController(r *gin.RouterGroup, driverService drivers.IDriverService)(controller *driverController){
	controller = &driverController{ driverService: driverService}
	g := r.Group("/drivers")
	{
		g.GET("",controller.GetAllDrivers)
		g.POST("", controller.RegisterDriver)
		g.GET("/:id", controller.GetDriverByID)
		g.PUT("/:id", controller.UpdateDriver)
		g.DELETE("/:id", controller.DeleteDriver)
	}
	return controller
}

func(c *driverController) RegisterDriver(ctx *gin.Context){
	var driverRequest dto.RegisterDriverRequest
	err := ctx.Bind(&driverRequest)
	if err != nil{
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":err.Error(),
		})
		return
	}
	driver := driverRequest.ToDriver()
	res, err := c.driverService.Register(&driver)

	if err != nil{
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{
		"driver":dto.FromDriveToResponse(res),
	})
}

func(c *driverController) UpdateDriver(ctx *gin.Context){
	id := ctx.Param("id")
	var driverRequest dto.UpdateDriverRequest

	err := ctx.Bind(&driverRequest)

	if err != nil{
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":err.Error(),
		})
		return
	}

	driver := driverRequest.ToDriver(id)
	res, err := c.driverService.Update(&driver)
	if err != nil{
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"task":dto.FromDriveToResponse(res),
	})
}

func(c *driverController) GetAllDrivers(ctx *gin.Context){
	res, err := c.driverService.GetAll()
	if err != nil{
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"divers":dto.FromDriveListToResponse(res),
	})
}

func(c *driverController) GetDriverByID(ctx *gin.Context){
	id := ctx.Param("id")
	res, err := c.driverService.GetByID(id)
	if err != nil{
		ctx.JSON(http.StatusNotFound, gin.H{
			"error":err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"driver":dto.FromDriveToResponse(res),
	})
}

func(c *driverController) DeleteDriver(ctx *gin.Context){
	id := ctx.Param("id")
	err := c.driverService.Delete(id)
	if err != nil{
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message":"eliminado correctamente",
	})
}
