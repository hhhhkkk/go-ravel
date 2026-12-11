package admin

import (
	"github.com/gin-gonic/gin"
	"github.com/hhhhkkk/goravel/internal/ginapi/admin/controller"
	"github.com/hhhhkkk/goravel/internal/ginapi/admin/middlware"
	"github.com/hhhhkkk/goravel/internal/ginapi/data"
	"github.com/hhhhkkk/goravel/internal/ginapi/service/service/admin"
)

type AdminServer struct{}

func NewRouter() *AdminServer {
	return &AdminServer{}
}

func (s *AdminServer) RegistryRoute(g *gin.Engine) {
	group := g.Group("/admin")


	repo := data.NewAdmin()
	as :=	admin.NewAdminService(repo)

	indexController := controller.NewIndexController()
	adminController := controller.NewAdminController(as)
	{
		group.GET("index", indexController.Index)
		group.POST("register", adminController.Add)
		group.POST("login", adminController.Login)
	}

	authGroup := g.Group("/admin").Use(middlware.Handle)
	{
		authGroup.GET("mfa", adminController.Mfa)
	}
}
