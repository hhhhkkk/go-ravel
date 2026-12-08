package dto

type RegisterDto struct {
	Name string `json:"name"`
	Password string `json:"password"`
	Mobile string `json:"mobile"`
	MfaOpen bool `json"mfa_open""`
	MfaSecret string `json:"mfa_secret,omitempty"`
	HeadImg string `json:"head_img, omitempty"`
}

