package common

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const DEFUALT_BUSINESS_CODE = http.StatusUnprocessableEntity

func CommonSuccess(ctx *gin.Context, data any) {
	ctx.JSON(http.StatusOK, data)
}

func CommonFail(ctx *gin.Context, err error) {
	ctx.AbortWithStatusJSON(DEFUALT_BUSINESS_CODE, gin.H{
		"msg": err.Error(),
	})
}
