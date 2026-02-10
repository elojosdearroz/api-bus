package controller

import (
	"net/http"

	"github.com/elojosdearroz/api-bus/modules/students"
	"github.com/elojosdearroz/api-bus/modules/students/internal/adapter/controller/dto"
	"github.com/gin-gonic/gin"
)

type studentController struct{
	studentService students.IStudentService
}

func NewStudentController(r *gin.RouterGroup, studentService students.IStudentService)(controller *studentController){
	controller = &studentController{studentService: studentService}
	r.GET("/students", controller.GetAllStudents)
	r.POST("/students",controller.RegisterStudent)
	r.GET("/students/:id",controller.GetStudentByID)
	r.PUT("/students/:id", controller.UpdateStudent)
	r.DELETE("/students/:id",controller.DeleteStudent)
	return controller
}

func (c *studentController) RegisterStudent(ctx *gin.Context){
	var studentRequest *dto.RegisterStudentRequest
	err := ctx.Bind(&studentRequest)
	if err != nil{
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	student := studentRequest.ToStudent()
	res, err := c.studentService.Register(&student)
	if err != nil{
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
	}
	ctx.JSON(http.StatusCreated, gin.H{
		"student": dto.FromStudentToResponse(res),
	})
}

func (c *studentController) GetAllStudents(ctx *gin.Context){
	res, err := c.studentService.GetAll()
	if err != nil{
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"students":dto.FromStudentListToResponse(res),
	})
}

func (c *studentController) GetStudentByID(ctx *gin.Context){
	id := ctx.Param("id")

	students, err := c.studentService.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error":err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"student":dto.FromStudentToResponse(students),
	})
}

func (c *studentController) UpdateStudent(ctx *gin.Context){
	id := ctx.Param("id")

	var studentRequest dto.UpdateStudentRequest

	err := ctx.Bind(&studentRequest)

	if err != nil{
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":err.Error(),
		})
		return
	}
	student := studentRequest.ToStudent(id)
	res, err := c.studentService.Update(&student)
	if err != nil{
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"task":dto.FromStudentToResponse(res),
	})
}

func (c *studentController) DeleteStudent(ctx *gin.Context){
	id:= ctx.Param("id")
	err := c.studentService.Delete(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message":"eliminado correctamente",
	})
}