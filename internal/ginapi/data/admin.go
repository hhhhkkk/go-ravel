package data

import (
	"context"
	"errors"

	"github.com/hhhhkkk/goravel/internal/ginapi/service/entity"
	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
)

type Admin struct {
	gorm.Model
	Name string `gorm:"column:name"`
	Password string
	Mobile string
	MfaOpen int
	MfaSecret string
	HeadImg string
	Uuid string
}

func NewAdmin() Admin {
	return Admin{}
}

func (Admin) TableName() string {
	return "admins"
}

func (Admin) toEntity(admin entity.AdminUser) Admin {
	mfaOpen := 0
	if admin.MfaOpen == true {
		mfaOpen = 1
	}
	return Admin{
		Name: admin.Name,
		Mobile: admin.Mobile,
		Password: admin.Password,
		MfaOpen:mfaOpen ,
		MfaSecret: admin.MfaSecret,
		HeadImg: admin.HeadImg,
		Uuid: admin.Uuid,
	}
}

func (a *Admin) Add(admin entity.AdminUser) (entity.AdminUser, error) {
	db, err := gorm.Open(getSqllite(), &gorm.Config{})
	if err != nil {
		return admin, err
	}
	ctx := context.Background()
	newAdmin := a.toEntity(admin)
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

