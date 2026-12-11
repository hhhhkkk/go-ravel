package admin

import (
	"encoding/base64"
)


func passwordEncrypt(passwd string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(passwd))
}

func passwordDecrypt(encrypt string) (string ,error) {
	b, err := base64.RawURLEncoding.DecodeString(encrypt)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
