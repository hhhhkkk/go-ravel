package entity

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const JWT_SECRET = "govaral"
const JWT_EXPIRE_AT = 3 * 24 * time.Hour

var ErrUnknownFormat = errors.New("unSupport format")

type userClaim struct {
	Id uint `json:"id"`
	jwt.RegisteredClaims
}

func GenJwt(id uint) (string, error) {
	uc := userClaim{
		Id: id,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(JWT_EXPIRE_AT)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS512, uc)
	return token.SignedString([]byte(JWT_SECRET))
}

func ParseJwt(token string) (int, error) {
	parsedToken, err := jwt.ParseWithClaims(token, &userClaim{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(JWT_SECRET), nil
	})
	if err != nil {
		return 0, nil
	}
	if claims, ok := parsedToken.Claims.(*userClaim); ok && parsedToken.Valid {
		return int(claims.Id), nil
	} else {
		return 0, ErrUnknownFormat
	}
}
