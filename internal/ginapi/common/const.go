package common

import (
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"sync"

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

func RootPath() string {
	value := sync.OnceValue(func() string {
		ret, err := filepath.Abs("")
		if err != nil {
			return ""
		}
		return ret
	})()
	return value
}

func AbsPath(path string) string {
	withRoot := fmt.Sprintf("%s/%s", RootPath(), path)

	fullPath, err := filepath.Abs(withRoot)
	if err != nil {
		return path
	}
	return fullPath
}
