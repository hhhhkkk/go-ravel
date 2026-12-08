package admin

import (
	"github.com/gin-gonic/gin"
	"github.com/hhhhkkk/goravel/internal/ginapi/admin/controller"
)

type AdminServer struct{}

func NewRouter() *AdminServer {
	return &AdminServer{}
}

func (s *AdminServer) RegistryRoute(g *gin.Engine) {
	group := g.Group("/admin")
	indexController := controller.NewIndexController()
	adminController := controller.NewAdminController()
	{
		group.GET("/index", indexController.Index)
		group.POST("register", adminController.Add)
	}
}
