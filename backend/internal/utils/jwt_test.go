package utils

import (
	"testing"

	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/assert"
)

func TestGenerateToken_WithTenantId(t *testing.T) {
	userId := int64(1)
	tenantId := "test-tenant-001"
	secret := "test-secret-key"
	expireSeconds := int64(86400)
	roleId := int64(1)

	token, err := GenerateToken(userId, tenantId, AccountTypeSubAccount, &roleId, secret, expireSeconds)

	assert.NoError(t, err)
	assert.NotNil(t, token)
	assert.Equal(t, expireSeconds, token.ExpiresIn)
	assert.NotEmpty(t, token.Token)
}

func TestGenerateToken_EmptyTenantId(t *testing.T) {
	userId := int64(1)
	tenantId := ""
	secret := "test-secret-key"
	expireSeconds := int64(86400)

	token, err := GenerateToken(userId, tenantId, AccountTypePlatform, nil, secret, expireSeconds)

	assert.NoError(t, err)
	assert.NotNil(t, token)
	assert.Equal(t, expireSeconds, token.ExpiresIn)
	assert.NotEmpty(t, token.Token)
}

func TestGenerateToken_TokenContainsCorrectClaims(t *testing.T) {
	userId := int64(123)
	tenantId := "test-tenant-002"
	secret := "test-secret-key"
	expireSeconds := int64(86400)
	roleId := int64(2)

	token, err := GenerateToken(userId, tenantId, AccountTypeSubAccount, &roleId, secret, expireSeconds)
	assert.NoError(t, err)

	claims := jwt.MapClaims{}
	parsedToken, err := jwt.ParseWithClaims(token.Token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	assert.NoError(t, err)
	assert.True(t, parsedToken.Valid)

	parsedUserId, ok := claims["userId"].(float64)
	assert.True(t, ok)
	assert.Equal(t, float64(userId), parsedUserId)

	parsedTenantId, ok := claims["tenantId"].(string)
	assert.True(t, ok)
	assert.Equal(t, tenantId, parsedTenantId)

	parsedAccountType, ok := claims["accountType"].(string)
	assert.True(t, ok)
	assert.Equal(t, string(AccountTypeSubAccount), parsedAccountType)

	parsedRoleId, ok := claims["roleId"].(float64)
	assert.True(t, ok)
	assert.Equal(t, float64(roleId), parsedRoleId)

	_, ok = claims["exp"].(float64)
	assert.True(t, ok)

	_, ok = claims["iat"].(float64)
	assert.True(t, ok)
}

func TestGenerateToken_EmptyTenantIdClaim(t *testing.T) {
	userId := int64(456)
	tenantId := ""
	secret := "test-secret-key"
	expireSeconds := int64(86400)

	token, err := GenerateToken(userId, tenantId, AccountTypePlatform, nil, secret, expireSeconds)
	assert.NoError(t, err)

	claims := jwt.MapClaims{}
	parsedToken, err := jwt.ParseWithClaims(token.Token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	assert.NoError(t, err)
	assert.True(t, parsedToken.Valid)

	parsedTenantId, ok := claims["tenantId"].(string)
	assert.True(t, ok)
	assert.Equal(t, "", parsedTenantId)

	parsedAccountType, ok := claims["accountType"].(string)
	assert.True(t, ok)
	assert.Equal(t, string(AccountTypePlatform), parsedAccountType)
}

func TestGenerateToken_InvalidSecret(t *testing.T) {
	userId := int64(789)
	tenantId := "test-tenant-003"
	secret := "test-secret-key"
	wrongSecret := "wrong-secret-key"
	expireSeconds := int64(86400)

	token, err := GenerateToken(userId, tenantId, AccountTypeSubAccount, nil, secret, expireSeconds)
	assert.NoError(t, err)

	claims := jwt.MapClaims{}
	_, err = jwt.ParseWithClaims(token.Token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(wrongSecret), nil
	})

	assert.Error(t, err)
}

func TestGeneratePlatformToken(t *testing.T) {
	userId := int64(1)
	secret := "test-secret-key"
	expireSeconds := int64(86400)
	roleId := int64(1)

	token, err := GeneratePlatformToken(userId, &roleId, secret, expireSeconds)

	assert.NoError(t, err)
	assert.NotNil(t, token)
	assert.Equal(t, expireSeconds, token.ExpiresIn)
	assert.NotEmpty(t, token.Token)

	claims := jwt.MapClaims{}
	parsedToken, err := jwt.ParseWithClaims(token.Token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	assert.NoError(t, err)
	assert.True(t, parsedToken.Valid)

	parsedTenantId, ok := claims["tenantId"].(string)
	assert.True(t, ok)
	assert.Equal(t, "", parsedTenantId)

	parsedAccountType, ok := claims["accountType"].(string)
	assert.True(t, ok)
	assert.Equal(t, string(AccountTypePlatform), parsedAccountType)
}

func TestGenerateSubAccountToken(t *testing.T) {
	userId := int64(1)
	tenantId := "test-tenant-004"
	secret := "test-secret-key"
	expireSeconds := int64(86400)
	roleId := int64(2)

	token, err := GenerateSubAccountToken(userId, tenantId, &roleId, secret, expireSeconds)

	assert.NoError(t, err)
	assert.NotNil(t, token)
	assert.Equal(t, expireSeconds, token.ExpiresIn)
	assert.NotEmpty(t, token.Token)

	claims := jwt.MapClaims{}
	parsedToken, err := jwt.ParseWithClaims(token.Token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	assert.NoError(t, err)
	assert.True(t, parsedToken.Valid)

	parsedTenantId, ok := claims["tenantId"].(string)
	assert.True(t, ok)
	assert.Equal(t, tenantId, parsedTenantId)

	parsedAccountType, ok := claims["accountType"].(string)
	assert.True(t, ok)
	assert.Equal(t, string(AccountTypeSubAccount), parsedAccountType)

	parsedRoleId, ok := claims["roleId"].(float64)
	assert.True(t, ok)
	assert.Equal(t, float64(roleId), parsedRoleId)
}

func TestGenerateToken_NilRoleId(t *testing.T) {
	userId := int64(1)
	tenantId := "test-tenant-005"
	secret := "test-secret-key"
	expireSeconds := int64(86400)

	token, err := GenerateSubAccountToken(userId, tenantId, nil, secret, expireSeconds)

	assert.NoError(t, err)
	assert.NotNil(t, token)

	claims := jwt.MapClaims{}
	parsedToken, err := jwt.ParseWithClaims(token.Token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	assert.NoError(t, err)
	assert.True(t, parsedToken.Valid)

	_, ok := claims["roleId"]
	assert.False(t, ok)
}
