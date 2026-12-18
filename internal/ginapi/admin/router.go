package admin

import (
	"net/http"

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
	as := admin.NewAdminService(repo)

	indexController := controller.NewIndexController()
	adminController := controller.NewAdminController(as)
	{
		group.GET("index", indexController.Index)
		group.POST("register", adminController.Add)
		group.POST("login", adminController.Login)
	}

	authGroup := g.Group("/admin")
	{
		authGroup.Use(middlware.Auth)
		authGroup.GET("mfa", adminController.Mfa)
		// casbin 相关
		casbinGroup := authGroup.Group("/casbin")
		casbinGroup.Use(middlware.Access)
		{
			casbinGroup.GET("/articles", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"articles": []string{}}) })
			casbinGroup.POST("/articles", func(c *gin.Context) { c.JSON(http.StatusCreated, gin.H{"created": true}) })
			casbinGroup.PUT("/articles/:id", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"updated": c.Param("id")}) })
			casbinGroup.DELETE("/articles/:id", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"deleted": c.Param("id")}) })
		}
	}
}
