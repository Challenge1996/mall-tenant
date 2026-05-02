package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
)

type JwtToken struct {
	Token     string
	ExpiresIn int64
}

func GenerateToken(userId int64, tenantId string, secret string, expireSeconds int64) (*JwtToken, error) {
	now := time.Now().Unix()
	expiresAt := now + expireSeconds

	claims := jwt.MapClaims{
		"userId":   userId,
		"tenantId": tenantId,
		"exp":      expiresAt,
		"iat":      now,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return nil, err
	}

	return &JwtToken{
		Token:     tokenString,
		ExpiresIn: expireSeconds,
	}, nil
}
