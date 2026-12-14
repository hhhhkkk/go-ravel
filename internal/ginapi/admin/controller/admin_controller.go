package controller

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hhhhkkk/goravel/internal/ginapi/common"
	"github.com/hhhhkkk/goravel/internal/ginapi/service/dto"
	adminService "github.com/hhhhkkk/goravel/internal/ginapi/service/service/admin"
)

type AdminController struct{
	adminService  *adminService.AdminService
}

func NewAdminController(adminService *adminService.AdminService) AdminController {
	return AdminController{
		adminService: adminService,
	}
}

func (ac AdminController) Add(ctx *gin.Context) {
	var registerDto = dto.RegisterDto{}
	if err := ctx.BindJSON(&registerDto); err != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"msg": err.Error(),
		})
		return
	}

	admin, err := ac.adminService.Register(registerDto)
	if err == nil {
		ctx.JSON(http.StatusOK, gin.H{
			"msg": fmt.Sprintf("welcome, %s", admin.Name),
		})
	} else {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": err.Error()})
	}
}

func (ac *AdminController) Login(ctx *gin.Context) {
	loginDto := dto.Login{}
	if err := ctx.ShouldBind(&loginDto); err != nil {
		common.CommonFail(ctx, err)
	}

	token, err :=  ac.adminService.Login(loginDto)
	if err != nil {
		if errors.Is(err, adminService.ErrNeedMfa) {
			ctx.AbortWithStatusJSON(200, gin.H{
				"code": 100001,
				"data": token,
				"msg": "need mfa",
			})
		} else {
			common.CommonFail(ctx, err)
		}
		return
	}
	common.CommonSuccess(ctx, gin.H{
		"token": token,
	})
}

func (ac AdminController) Mfa(ctx *gin.Context) {
	uid, err := common.ParseUid(ctx)
	if err != nil {
		common.CommonFail(ctx, err)
	}

	mfa, err := ac.adminService.SetMfa(uid)
	if err != nil {
		common.CommonFail(ctx, err)
	}
	common.CommonSuccess(ctx, gin.H{
		"str": mfa.Str,
		"img": mfa.Img,
	})
}
