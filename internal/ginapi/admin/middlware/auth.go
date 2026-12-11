package middlware

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/hhhhkkk/goravel/internal/ginapi/common"
	"github.com/hhhhkkk/goravel/internal/ginapi/service/entity"
)

var ErrNoHeader error = errors.New("login")

func Handle(ctx *gin.Context) {
	header := ctx.GetHeader("Authorization")
	if len(header) == 0 {
		common.CommonFail(ctx, ErrNoHeader)
	}
	id, err := entity.ParseJwt(header)
	if err != nil {
		common.CommonFail(ctx, err)
	}
	ctx.Set("uid", uint(id))
	ctx.Next()
}
