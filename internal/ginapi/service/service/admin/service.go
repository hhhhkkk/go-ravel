package admin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hhhhkkk/goravel/internal/ginapi/cache"
	"github.com/hhhhkkk/goravel/internal/ginapi/common"
	"github.com/hhhhkkk/goravel/internal/ginapi/service/dto"
	"github.com/hhhhkkk/goravel/internal/ginapi/service/entity"
	"github.com/pquerna/otp/totp"
)

type IAdminModel interface{
	Add(admin entity.AdminUser) (entity.AdminUser, error)
	UniqueIdentity(admin entity.AdminUser) bool

	FindByName(admin entity.AdminUser) (entity.AdminUser, error)
	FindById(admin entity.AdminUser) (entity.AdminUser, error)
	SetMfa(admin entity.AdminUser) (entity.AdminUser, error)
}

type AdminService struct {
	repo IAdminModel
}

var ErrNeedMfa = errors.New("Mfa")
var ErrUserNameOrPassword = errors.New("username or password not match")
var ErrMfaNotMatch = errors.New("Mfa not match")

func NewAdminService(repo IAdminModel) *AdminService {
	return &AdminService{
		repo: repo,
	}
}

func (s *AdminService) Register(dto dto.RegisterDto) (entity.AdminUser, error) {

	admin := entity.AdminUser{
		Name: dto.Name,
		Password: passwordEncrypt(dto.Password),
		Mobile: dto.Mobile,
		MfaOpen: dto.MfaOpen,
		MfaSecret: dto.MfaSecret,
		HeadImg: dto.HeadImg,
	}

	if !s.repo.UniqueIdentity(admin) {
		return admin, errors.New("mobile is not unique")
	}
	admin, err := s.repo.Add(admin)
	if err != nil {
		return admin, err
	}
	return admin, nil
}

func (AdminService) loginCacheKey(admin entity.AdminUser) string {
	return fmt.Sprintf("User:Login:jwt:%d", admin.Id)
}

// Login
func (s *AdminService) Login(dto dto.Login) (string, error) {
	if len(strings.Trim(dto.Name, "")) == 0 || len(strings.Trim(dto.Password, "")) == 0 {
		return "", errors.New("retry.")
	}
	hasMfaCode := dto.MfaCode != ""

	adminEntity, err := s.repo.FindByName(dto.ToEntity())
	if err != nil {
		return "", ErrUserNameOrPassword
	}

	if adminEntity.Password != passwordEncrypt(dto.Password) {
		return "", ErrUserNameOrPassword
	}
	if adminEntity.MfaOpen {
		if !hasMfaCode {
			return "", ErrNeedMfa
		}

		ok := totp.Validate(dto.MfaCode, adminEntity.MfaSecret)
		if !ok {
			return "",ErrMfaNotMatch
		}
	}


	token, err := entity.GenJwt(adminEntity.Id)
	if err != nil {
		return "", err
	}

	ctx := context.Background()
	redis, err := cache.GetClient(ctx)
	if err != nil {
		return "", err
	}

	res := redis.SetNX(ctx, s.loginCacheKey(adminEntity), token, 2 * time.Hour)
	if res.Err() != nil {
		return "", res.Err()
	}
	return token, nil
}

func (s *AdminService) FindByUid(uid int) (entity.AdminUser, error) {
	return s.repo.FindById(entity.AdminUser{Id: uint(uid)})
}

func (s *AdminService) SetMfa(uid int) (dto.Mfa, error) {
	ret := dto.Mfa{}

	au, err := s.FindByUid(uid)
	if err != nil {
		return ret, err
	}
	secret := fmt.Sprintf("%s:%d",au.Name, uid)
	realSecret, err := totp.Generate(totp.GenerateOpts{
		Issuer: common.APP_NAME,
		AccountName: secret,
	})
	if err != nil {
		return ret, err
	}
	au.MfaOpen = true
	au.MfaSecret = realSecret.Secret()
	au, err = s.repo.SetMfa(au)
	if err != nil {
		return ret, err
	}
	ret.Str = realSecret.String()
	tmpImg, err := realSecret.Image(20, 20)
	if err != nil{
		return ret, nil
	}
	ret.Img = tmpImg
	return ret, nil
}
