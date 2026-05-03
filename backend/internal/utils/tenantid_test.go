package utils

import (
	"testing"
)

func TestTenantIdPrefix(t *testing.T) {
	if TenantIdPrefix != "MT" {
		t.Errorf("Expected TenantIdPrefix to be 'MT', got '%s'", TenantIdPrefix)
	}
}

func TestTenantIdLength(t *testing.T) {
	if TenantIdLength != 10 {
		t.Errorf("Expected TenantIdLength to be 10, got %d", TenantIdLength)
	}
}
