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
		tenantId := m.extractTenantId(r)
		ctx := context.WithValue(r.Context(), "tenantId", tenantId)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func (m *TenantMiddleware) Middleware() rest.Middleware {
	return rest.ToMiddleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenantId := m.extractTenantId(r)
			ctx := context.WithValue(r.Context(), "tenantId", tenantId)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
}

func (m *TenantMiddleware) extractTenantId(r *http.Request) string {
	tenantId := r.Header.Get("X-Tenant-Id")
	if tenantId != "" {
		return tenantId
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && parts[0] == "Bearer" {
			tenantIdFromToken := m.extractTenantIdFromToken(parts[1])
			if tenantIdFromToken != "" {
				return tenantIdFromToken
			}
		}
	}

	return ""
}

func (m *TenantMiddleware) extractTenantIdFromToken(tokenString string) string {
	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(m.secret), nil
	})

	if err != nil || !token.Valid {
		logx.Error("从Token中提取tenantId失败:", err)
		return ""
	}

	tenantId, ok := claims["tenantId"].(string)
	if !ok {
		return ""
	}

	return tenantId
}
