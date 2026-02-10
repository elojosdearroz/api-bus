package drivers

import "github.com/gin-gonic/gin"

type Module struct {
	Service            IDriverService
	RegisterController func(*gin.RouterGroup)
}

func (m *Module) RegisterHTTPHandlers(r *gin.RouterGroup) {
	if m.RegisterController != nil {
		m.RegisterController(r)
	}
}