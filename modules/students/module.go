package students

import "github.com/gin-gonic/gin"

type Module struct {
	Service            IStudentService
	RegisterController func(*gin.RouterGroup)
}

func (m *Module) RegisterHTTPHandlers(r *gin.RouterGroup){
	if m.RegisterController != nil{
		m.RegisterController(r)
	}
}