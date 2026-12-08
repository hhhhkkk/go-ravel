package controller

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hhhhkkk/goravel/internal/ginapi/service/dto"
	adminService "github.com/hhhhkkk/goravel/internal/ginapi/service/service/admin"
)

type AdminController struct{
}

func NewAdminController() AdminController {
	return AdminController{}
}

func (u AdminController) Add(ctx *gin.Context) {
	var registerDto = dto.RegisterDto{}
	if err := ctx.BindJSON(&registerDto); err != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"msg": err.Error(),
		})
		return
	}

	service := adminService.AdminService{}
	admin, err := service.Register(registerDto)
	if err == nil {
		ctx.JSON(http.StatusOK, gin.H{
			"msg": fmt.Sprintf("welcome, %s", admin.Name),
		})
	} else {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": err.Error()})
	}
}
