package entity

type AdminUser struct {
	Id uint `json:"id"`
	Name string `json:"name"`
	Password string `json:"password"`
	Mobile string `json:"mobile"`
	MfaOpen bool `json"mfa_open""`
	MfaSecret string `json:"mfa_secret"`
	HeadImg string `json:"head_img"`
	Uuid string `json:"uuid"`
}
