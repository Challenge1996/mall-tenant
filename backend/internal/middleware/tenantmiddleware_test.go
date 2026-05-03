package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/assert"
)

func TestTenantMiddleware_ExtractFromHeader(t *testing.T) {
	middleware := NewTenantMiddleware("test-secret")
	
	testTenantId := "test-tenant-001"
	
	req := httptest.NewRequest("GET", "/api/test", nil)
	req.Header.Set("X-Tenant-Id", testTenantId)
	
	recorder := httptest.NewRecorder()
	
	handler := middleware.Handle(func(w http.ResponseWriter, r *http.Request) {
		tenantId := r.Context().Value("tenantId")
		assert.NotNil(t, tenantId)
		assert.Equal(t, testTenantId, tenantId.(string))
		w.WriteHeader(http.StatusOK)
	})
	
	handler.ServeHTTP(recorder, req)
	
	assert.Equal(t, http.StatusOK, recorder.Code)
}

func TestTenantMiddleware_ExtractFromToken(t *testing.T) {
	secret := "test-secret-key"
	middleware := NewTenantMiddleware(secret)
	
	testTenantId := "test-tenant-002"
	testUserId := int64(1)
	
	claims := jwt.MapClaims{
		"userId":   testUserId,
		"tenantId": testTenantId,
		"exp":      9999999999,
		"iat":      1600000000,
	}
	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	assert.NoError(t, err)
	
	req := httptest.NewRequest("GET", "/api/test", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	
	recorder := httptest.NewRecorder()
	
	handler := middleware.Handle(func(w http.ResponseWriter, r *http.Request) {
		tenantId := r.Context().Value("tenantId")
		assert.NotNil(t, tenantId)
		assert.Equal(t, testTenantId, tenantId.(string))
		w.WriteHeader(http.StatusOK)
	})
	
	handler.ServeHTTP(recorder, req)
	
	assert.Equal(t, http.StatusOK, recorder.Code)
}

func TestTenantMiddleware_HeaderPriorityOverToken(t *testing.T) {
	secret := "test-secret-key"
	middleware := NewTenantMiddleware(secret)
	
	headerTenantId := "header-tenant-id"
	tokenTenantId := "token-tenant-id"
	testUserId := int64(1)
	
	claims := jwt.MapClaims{
		"userId":   testUserId,
		"tenantId": tokenTenantId,
		"exp":      9999999999,
		"iat":      1600000000,
	}
	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	assert.NoError(t, err)
	
	req := httptest.NewRequest("GET", "/api/test", nil)
	req.Header.Set("X-Tenant-Id", headerTenantId)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	
	recorder := httptest.NewRecorder()
	
	handler := middleware.Handle(func(w http.ResponseWriter, r *http.Request) {
		tenantId := r.Context().Value("tenantId")
		assert.NotNil(t, tenantId)
		assert.Equal(t, headerTenantId, tenantId.(string))
		w.WriteHeader(http.StatusOK)
	})
	
	handler.ServeHTTP(recorder, req)
	
	assert.Equal(t, http.StatusOK, recorder.Code)
}

func TestTenantMiddleware_EmptyTenantId(t *testing.T) {
	middleware := NewTenantMiddleware("test-secret")
	
	req := httptest.NewRequest("GET", "/api/test", nil)
	
	recorder := httptest.NewRecorder()
	
	handler := middleware.Handle(func(w http.ResponseWriter, r *http.Request) {
		tenantId := r.Context().Value("tenantId")
		assert.NotNil(t, tenantId)
		assert.Equal(t, "", tenantId.(string))
		w.WriteHeader(http.StatusOK)
	})
	
	handler.ServeHTTP(recorder, req)
	
	assert.Equal(t, http.StatusOK, recorder.Code)
}

func TestTenantMiddleware_InvalidToken(t *testing.T) {
	middleware := NewTenantMiddleware("test-secret")
	
	invalidToken := "invalid-token-string"
	
	req := httptest.NewRequest("GET", "/api/test", nil)
	req.Header.Set("Authorization", "Bearer "+invalidToken)
	
	recorder := httptest.NewRecorder()
	
	handler := middleware.Handle(func(w http.ResponseWriter, r *http.Request) {
		tenantId := r.Context().Value("tenantId")
		assert.NotNil(t, tenantId)
		assert.Equal(t, "", tenantId.(string))
		w.WriteHeader(http.StatusOK)
	})
	
	handler.ServeHTTP(recorder, req)
	
	assert.Equal(t, http.StatusOK, recorder.Code)
}

func TestTenantMiddleware_TokenWithoutTenantId(t *testing.T) {
	secret := "test-secret-key"
	middleware := NewTenantMiddleware(secret)
	
	testUserId := int64(1)
	
	claims := jwt.MapClaims{
		"userId": testUserId,
		"exp":    9999999999,
		"iat":    1600000000,
	}
	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	assert.NoError(t, err)
	
	req := httptest.NewRequest("GET", "/api/test", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	
	recorder := httptest.NewRecorder()
	
	handler := middleware.Handle(func(w http.ResponseWriter, r *http.Request) {
		tenantId := r.Context().Value("tenantId")
		assert.NotNil(t, tenantId)
		assert.Equal(t, "", tenantId.(string))
		w.WriteHeader(http.StatusOK)
	})
	
	handler.ServeHTTP(recorder, req)
	
	assert.Equal(t, http.StatusOK, recorder.Code)
}

func TestTenantMiddleware_MiddlewareMethod(t *testing.T) {
	middleware := NewTenantMiddleware("test-secret")
	
	testTenantId := "test-tenant-003"
	
	req := httptest.NewRequest("GET", "/api/test", nil)
	req.Header.Set("X-Tenant-Id", testTenantId)
	
	recorder := httptest.NewRecorder()
	
	mw := middleware.Middleware()
	
	finalHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tenantId := r.Context().Value("tenantId")
		assert.NotNil(t, tenantId)
		assert.Equal(t, testTenantId, tenantId.(string))
		w.WriteHeader(http.StatusOK)
	})
	
	handler := mw(finalHandler)
	handler.ServeHTTP(recorder, req)
	
	assert.Equal(t, http.StatusOK, recorder.Code)
}
