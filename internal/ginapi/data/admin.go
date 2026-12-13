package data

import (
	"context"
	"errors"

	"github.com/hhhhkkk/goravel/internal/ginapi/service/entity"
	"github.com/hhhhkkk/goravel/internal/ginapi/service/service/admin"
	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
)

type Admin struct {
	gorm.Model
	Name string
	Password string
	Mobile string
	MfaOpen int
	MfaSecret string
	HeadImg string
	Uuid string
}

var _ admin.IAdminModel = (*Admin)(nil)

func NewAdmin() *Admin {
	return &Admin{}
}

func (Admin) TableName() string {
	return "admins"
}

func (a Admin) toEntity() entity.AdminUser {
	mfaOpen := false
	if a.MfaOpen == 1 {
		mfaOpen = true
	}
	return entity.AdminUser{
		Id: a.ID,
		Name: a.Name,
		Mobile: a.Mobile,
		Password: a.Password,
		MfaOpen: mfaOpen ,
		MfaSecret: a.MfaSecret,
		HeadImg: a.HeadImg,
		Uuid: a.Uuid,
	}
}

func (a *Admin) Add(admin entity.AdminUser) (entity.AdminUser, error) {
	db, err := gorm.Open(getSqllite(), &gorm.Config{})
	if err != nil {
		return admin, err
	}
	ctx := context.Background()
	mfaOpen := 0
	if admin.MfaOpen {
		mfaOpen = 1
	}
	newAdmin := Admin{
		Name: admin.Name,
		Mobile: admin.Mobile,
		Password: admin.Password,
		MfaOpen: mfaOpen,
		MfaSecret: a.MfaSecret,
		HeadImg: a.HeadImg,
		Uuid: a.Uuid,
	}
	newAdmin.Uuid = uuid.NewV4().String()
	err = gorm.G[Admin](db).Create(ctx, &newAdmin)
	if err != nil {
		return admin, err
	}
	admin.Id = newAdmin.ID
	return admin, nil
}

func (a *Admin) UniqueIdentity(admin entity.AdminUser) bool {
	db, err := gorm.Open(getSqllite(), &gorm.Config{})
	if err != nil {
		return false
	}
	ctx := context.Background()
	exists, err := gorm.G[Admin](db).Where("mobile = ?", admin.Mobile).First(ctx)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return false
	}
	if admin.Mobile == exists.Mobile {
		return false
	}
	return true
}

func (a *Admin) FindByName(admin entity.AdminUser) (entity.AdminUser, error) {
	nameAdmin := entity.AdminUser{}
	db, err := gorm.Open(getSqllite(), &gorm.Config{})
	if err != nil {
		return nameAdmin, err
	}
	ctx := context.Background()
	result, err := gorm.G[Admin](db).Where("name = ?", admin.Name).First(ctx)
	if err != nil {
		return nameAdmin, err
	}
	return result.toEntity(), nil
}

func (a *Admin) FindById(admin entity.AdminUser) (entity.AdminUser, error) {
	nameAdmin := entity.AdminUser{}
	db, err := gorm.Open(getSqllite(), &gorm.Config{})
	if err != nil {
		return nameAdmin, err
	}
	ctx := context.Background()
	result, err := gorm.G[Admin](db).Where("id = ?", admin.Id).First(ctx)
	if err != nil {
		return nameAdmin, err
	}
	return result.toEntity(), nil
}

func (a *Admin) SetMfa(admin entity.AdminUser) (entity.AdminUser, error) {
	db, err := gorm.Open(getSqllite(), &gorm.Config{})
	if err != nil {
		return admin, err
	}

	ctx := context.Background()
	_, err = gorm.G[Admin](db).Where("id = ?", admin.Id).Updates(ctx, Admin{
		MfaSecret: admin.MfaSecret,
		MfaOpen: 1,
	})
	return admin, err
}
