package dto

import (
	"image"

	"github.com/hhhhkkk/goravel/internal/ginapi/service/entity"
)

type RegisterDto struct {
	Name string `json:"name"`
	Password string `json:"password"`
	Mobile string `json:"mobile"`
	MfaOpen bool `json"mfa_open""`
	MfaSecret string `json:"mfa_secret,omitempty"`
	HeadImg string `json:"head_img, omitempty"`
}

type Login struct {
	Name string `json:"name"`
	Password string `json:"password"`
	MfaCode string `json:"mfa_code"`
}

func (l Login) ToEntity() entity.AdminUser {
	return entity.AdminUser{
		Name: l.Name,
		Password: l.Password,
	}
}


type Mfa struct {
	Str string
	Img image.Image
}
