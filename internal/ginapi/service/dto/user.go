package dto

type CreateUserDto struct {
	name string `json:"name"`
	password string `json:"password"`
	mobile string
	mfa_open bool
	mfa_secret string
	head_img string
}
