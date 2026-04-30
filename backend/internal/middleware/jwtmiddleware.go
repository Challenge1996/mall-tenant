package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

type JwtMiddleware struct {
	secret string
}

func NewJwtMiddleware(secret string) *JwtMiddleware {
	return &JwtMiddleware{
		secret: secret,
	}
}

func (m *JwtMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "未授权访问", http.StatusUnauthorized)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			http.Error(w, "认证格式错误", http.StatusUnauthorized)
			return
		}

		token, claims, err := m.parseToken(parts[1])
		if err != nil || !token.Valid {
			http.Error(w, "Token无效或已过期", http.StatusUnauthorized)
			return
		}

		userId, ok := claims["userId"].(float64)
		if !ok {
			http.Error(w, "Token解析失败", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), "userId", int64(userId))
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func (m *JwtMiddleware) Middleware() rest.Middleware {
	return rest.ToMiddleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "未授权访问", http.StatusUnauthorized)
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if !(len(parts) == 2 && parts[0] == "Bearer") {
				http.Error(w, "认证格式错误", http.StatusUnauthorized)
				return
			}

			token, claims, err := m.parseToken(parts[1])
			if err != nil || !token.Valid {
				http.Error(w, "Token无效或已过期", http.StatusUnauthorized)
				return
			}

			userId, ok := claims["userId"].(float64)
			if !ok {
				http.Error(w, "Token解析失败", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), "userId", int64(userId))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
}

func (m *JwtMiddleware) parseToken(tokenString string) (*jwt.Token, jwt.MapClaims, error) {
	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(m.secret), nil
	})

	if err != nil {
		logx.Error("JWT解析错误:", err)
		return nil, nil, err
	}

	return token, claims, nil
}
