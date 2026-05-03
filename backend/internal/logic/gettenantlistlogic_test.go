package logic

import (
	"reflect"
	"testing"
)

func TestGetTenantListReqStructTags(t *testing.T) {
	req := GetTenantListReq{}
	reqType := reflect.TypeOf(req)

	tests := []struct {
		fieldName    string
		expectedTag  string
	}{
		{"Page", "page,default=1"},
		{"PageSize", "pageSize,default=10"},
		{"ShopName", "shopName,optional"},
		{"ContactPhone", "contactPhone,optional"},
		{"ShopStatus", "shopStatus,optional"},
	}

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			field, found := reqType.FieldByName(tt.fieldName)
			if !found {
				t.Errorf("Field %s not found in GetTenantListReq", tt.fieldName)
				return
			}

			actualTag := field.Tag.Get("form")
			if actualTag != tt.expectedTag {
				t.Errorf("Field %s form tag mismatch: expected %q, got %q", 
					tt.fieldName, tt.expectedTag, actualTag)
			}
		})
	}
}

func TestGetTenantListReqFieldTypes(t *testing.T) {
	req := GetTenantListReq{}
	reqType := reflect.TypeOf(req)

	tests := []struct {
		fieldName     string
		expectedType  string
	}{
		{"Page", "int64"},
		{"PageSize", "int64"},
		{"ShopName", "string"},
		{"ContactPhone", "string"},
		{"ShopStatus", "*int64"},
	}

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			field, found := reqType.FieldByName(tt.fieldName)
			if !found {
				t.Errorf("Field %s not found in GetTenantListReq", tt.fieldName)
				return
			}

			actualType := field.Type.String()
			if actualType != tt.expectedType {
				t.Errorf("Field %s type mismatch: expected %s, got %s", 
					tt.fieldName, tt.expectedType, actualType)
			}
		})
	}
}
