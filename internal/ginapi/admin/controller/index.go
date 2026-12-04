package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hhhhkkk/goravel/internal/ginapi/service/dto"
	index "github.com/hhhhkkk/goravel/internal/ginapi/service/service/Index"
)

type IndexController struct{
	index index.IIndexService
}

func NewIndexController() *IndexController {
	return &IndexController{
		index: &index.IndexService{},
	}
}

func (s IndexController) Index(ctx *gin.Context) {
	name := ctx.Query("name")
	if len(name) == 0 {
		name = "goravel"
	}

	dto := dto.NewIndexDto()
	dto.SetName(name)
	data := s.index.Index(ctx, dto)
	ctx.JSON(http.StatusOK, gin.H{
		"msg": data,
	})
}
