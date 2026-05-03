package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
)

type JwtToken struct {
	Token     string
	ExpiresIn int64
}

type AccountType string

const (
	AccountTypePlatform   AccountType = "platform"
	AccountTypeSubAccount AccountType = "sub_account"
)

func GenerateToken(userId int64, tenantId string, accountType AccountType, roleId *int64, secret string, expireSeconds int64) (*JwtToken, error) {
	now := time.Now().Unix()
	expiresAt := now + expireSeconds

	claims := jwt.MapClaims{
		"userId":      userId,
		"tenantId":    tenantId,
		"accountType": accountType,
		"exp":         expiresAt,
		"iat":         now,
	}

	if roleId != nil {
		claims["roleId"] = *roleId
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

func GeneratePlatformToken(userId int64, roleId *int64, secret string, expireSeconds int64) (*JwtToken, error) {
	return GenerateToken(userId, "", AccountTypePlatform, roleId, secret, expireSeconds)
}

func GenerateSubAccountToken(userId int64, tenantId string, roleId *int64, secret string, expireSeconds int64) (*JwtToken, error) {
	return GenerateToken(userId, tenantId, AccountTypeSubAccount, roleId, secret, expireSeconds)
}
