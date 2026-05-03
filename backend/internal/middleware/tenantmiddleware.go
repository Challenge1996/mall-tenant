package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

type TenantMiddleware struct {
	secret string
}

func NewTenantMiddleware(secret string) *TenantMiddleware {
	return &TenantMiddleware{
		secret: secret,
	}
}

func (m *TenantMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := m.extractAndSetContextValues(r)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func (m *TenantMiddleware) Middleware() rest.Middleware {
	return rest.ToMiddleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := m.extractAndSetContextValues(r)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
}

func (m *TenantMiddleware) extractAndSetContextValues(r *http.Request) context.Context {
	ctx := r.Context()

	tenantId := r.Header.Get("X-Tenant-Id")
	accountType := ""
	var roleId *int64

	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && parts[0] == "Bearer" {
			tokenInfo := m.extractTokenInfo(parts[1])
			
			if tenantId == "" && tokenInfo.TenantId != "" {
				tenantId = tokenInfo.TenantId
			}
			
			accountType = tokenInfo.AccountType
			roleId = tokenInfo.RoleId
		}
	}

	ctx = context.WithValue(ctx, "tenantId", tenantId)
	ctx = context.WithValue(ctx, "accountType", accountType)
	if roleId != nil {
		ctx = context.WithValue(ctx, "roleId", *roleId)
	}

	return ctx
}

type TokenInfo struct {
	TenantId    string
	AccountType string
	RoleId      *int64
}

func (m *TenantMiddleware) extractTokenInfo(tokenString string) TokenInfo {
	info := TokenInfo{}

	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(m.secret), nil
	})

	if err != nil || !token.Valid {
		logx.Error("从Token中提取信息失败:", err)
		return info
	}

	if tenantId, ok := claims["tenantId"].(string); ok {
		info.TenantId = tenantId
	}

	if accountType, ok := claims["accountType"].(string); ok {
		info.AccountType = accountType
	}

	if roleIdFloat, ok := claims["roleId"].(float64); ok {
		roleId := int64(roleIdFloat)
		info.RoleId = &roleId
	}

	return info
}

func GetTenantIdFromContext(ctx context.Context) string {
	tenantId, ok := ctx.Value("tenantId").(string)
	if !ok {
		return ""
	}
	return tenantId
}

func GetAccountTypeFromContext(ctx context.Context) string {
	accountType, ok := ctx.Value("accountType").(string)
	if !ok {
		return ""
	}
	return accountType
}

func GetRoleIdFromContext(ctx context.Context) *int64 {
	roleId, ok := ctx.Value("roleId").(int64)
	if !ok {
		return nil
	}
	return &roleId
}

func IsPlatformAdmin(ctx context.Context) bool {
	accountType := GetAccountTypeFromContext(ctx)
	return accountType == "platform"
}

func IsSubAccount(ctx context.Context) bool {
	accountType := GetAccountTypeFromContext(ctx)
	return accountType == "sub_account"
}
