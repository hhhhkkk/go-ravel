package admin

import (
	"errors"

	"github.com/hhhhkkk/goravel/internal/ginapi/data"
	"github.com/hhhhkkk/goravel/internal/ginapi/service/dto"
	"github.com/hhhhkkk/goravel/internal/ginapi/service/entity"
)

type IAdminModel interface{
	Add(admin entity.AdminUser) (entity.AdminUser, error)
	UniqueIdentity(admin entity.AdminUser) bool
}

type AdminService struct {}

func (s *AdminService) Register(dto dto.RegisterDto) (entity.AdminUser, error) {
	repo := data.NewAdmin()

	admin := entity.AdminUser{
		Name: dto.Name,
		Password: dto.Password,
		Mobile: dto.Mobile,
		MfaOpen: dto.MfaOpen,
		MfaSecret: dto.MfaSecret,
		HeadImg: dto.HeadImg,
	}

	if !repo.UniqueIdentity(admin) {
		return admin, errors.New("mobile is not unique")
	}
	admin, err := repo.Add(admin)
	if err != nil {
		return admin, err
	}
	return admin, nil
}
