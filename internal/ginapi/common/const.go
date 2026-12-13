package common

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

const DEFUALT_BUSINESS_CODE = http.StatusUnprocessableEntity

const APP_NAME = "goravel"

var DefaultUidZero = errors.New("need login")

func CommonSuccess(ctx *gin.Context, data any) {
	ctx.JSON(http.StatusOK, data)
}

func CommonFail(ctx *gin.Context, err error) {
	ctx.AbortWithStatusJSON(DEFUALT_BUSINESS_CODE, gin.H{
		"msg": err.Error(),
	})
}

func ParseUid(ctx *gin.Context) (int, error) {
	uid := ctx.GetInt("uid")
	if uid == 0 {
		return uid, DefaultUidZero
	}
	return uid, nil
}
