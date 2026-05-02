package model

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewTenantScope(t *testing.T) {
	tenantId := "test-tenant-001"
	scope := NewTenantScope(tenantId)
	
	assert.NotNil(t, scope)
	assert.Equal(t, tenantId, scope.GetTenantId())
}

func TestTenantScope_GetTenantId(t *testing.T) {
	tenantId := "test-tenant-002"
	scope := NewTenantScope(tenantId)
	
	assert.Equal(t, tenantId, scope.GetTenantId())
}

func TestTenantScope_IsPlatformAdmin_EmptyTenantId(t *testing.T) {
	scope := NewTenantScope("")
	
	assert.True(t, scope.IsPlatformAdmin())
}

func TestTenantScope_IsPlatformAdmin_WithTenantId(t *testing.T) {
	scope := NewTenantScope("test-tenant-003")
	
	assert.False(t, scope.IsPlatformAdmin())
}

func TestGetTenantIdFromContext_EmptyContext(t *testing.T) {
	ctx := context.Background()
	
	tenantId := GetTenantIdFromContext(ctx)
	
	assert.Equal(t, "", tenantId)
}

func TestGetTenantIdFromContext_WithTenantId(t *testing.T) {
	expectedTenantId := "test-tenant-004"
	ctx := context.WithValue(context.Background(), "tenantId", expectedTenantId)
	
	tenantId := GetTenantIdFromContext(ctx)
	
	assert.Equal(t, expectedTenantId, tenantId)
}

func TestGetTenantIdFromContext_WrongType(t *testing.T) {
	ctx := context.WithValue(context.Background(), "tenantId", 12345)
	
	tenantId := GetTenantIdFromContext(ctx)
	
	assert.Equal(t, "", tenantId)
}

func TestGetTenantScopeFromContext_EmptyContext(t *testing.T) {
	ctx := context.Background()
	
	scope := GetTenantScopeFromContext(ctx)
	
	assert.NotNil(t, scope)
	assert.True(t, scope.IsPlatformAdmin())
	assert.Equal(t, "", scope.GetTenantId())
}

func TestGetTenantScopeFromContext_WithTenantId(t *testing.T) {
	expectedTenantId := "test-tenant-005"
	ctx := context.WithValue(context.Background(), "tenantId", expectedTenantId)
	
	scope := GetTenantScopeFromContext(ctx)
	
	assert.NotNil(t, scope)
	assert.False(t, scope.IsPlatformAdmin())
	assert.Equal(t, expectedTenantId, scope.GetTenantId())
}

func TestNewTenantConditionBuilder(t *testing.T) {
	scope := NewTenantScope("test-tenant-006")
	builder := NewTenantConditionBuilder(scope)
	
	assert.NotNil(t, builder)
}

func TestTenantConditionBuilder_BuildWhereClause_PlatformAdmin(t *testing.T) {
	scope := NewTenantScope("")
	builder := NewTenantConditionBuilder(scope)
	
	whereClause, args := builder.BuildWhereClause("")
	
	assert.Equal(t, "WHERE `deleted` = 0", whereClause)
	assert.Empty(t, args)
}

func TestTenantConditionBuilder_BuildWhereClause_TenantAdmin(t *testing.T) {
	tenantId := "test-tenant-007"
	scope := NewTenantScope(tenantId)
	builder := NewTenantConditionBuilder(scope)
	
	whereClause, args := builder.BuildWhereClause("")
	
	assert.Equal(t, "WHERE `deleted` = 0 AND `tenant_id` = ?", whereClause)
	assert.Len(t, args, 1)
	assert.Equal(t, tenantId, args[0])
}

func TestTenantConditionBuilder_BuildWhereClause_WithTableAlias_PlatformAdmin(t *testing.T) {
	scope := NewTenantScope("")
	builder := NewTenantConditionBuilder(scope)
	
	whereClause, args := builder.BuildWhereClause("t")
	
	assert.Equal(t, "WHERE `deleted` = 0", whereClause)
	assert.Empty(t, args)
}

func TestTenantConditionBuilder_BuildWhereClause_WithTableAlias_TenantAdmin(t *testing.T) {
	tenantId := "test-tenant-008"
	scope := NewTenantScope(tenantId)
	builder := NewTenantConditionBuilder(scope)
	
	whereClause, args := builder.BuildWhereClause("t")
	
	assert.Equal(t, "WHERE `deleted` = 0 AND `t`.`tenant_id` = ?", whereClause)
	assert.Len(t, args, 1)
	assert.Equal(t, tenantId, args[0])
}

func TestTenantConditionBuilder_AppendTenantConditions_PlatformAdmin(t *testing.T) {
	scope := NewTenantScope("")
	builder := NewTenantConditionBuilder(scope)
	
	initialConditions := []string{"`id` = ?"}
	initialArgs := []interface{}{int64(1)}
	
	conditions, args := builder.AppendTenantConditions(initialConditions, initialArgs, "")
	
	assert.Len(t, conditions, 2)
	assert.Contains(t, conditions, "`id` = ?")
	assert.Contains(t, conditions, "`deleted` = 0")
	assert.Len(t, args, 1)
	assert.Equal(t, int64(1), args[0])
}

func TestTenantConditionBuilder_AppendTenantConditions_TenantAdmin(t *testing.T) {
	tenantId := "test-tenant-009"
	scope := NewTenantScope(tenantId)
	builder := NewTenantConditionBuilder(scope)
	
	initialConditions := []string{"`id` = ?"}
	initialArgs := []interface{}{int64(1)}
	
	conditions, args := builder.AppendTenantConditions(initialConditions, initialArgs, "")
	
	assert.Len(t, conditions, 3)
	assert.Contains(t, conditions, "`id` = ?")
	assert.Contains(t, conditions, "`deleted` = 0")
	assert.Contains(t, conditions, "`tenant_id` = ?")
	assert.Len(t, args, 2)
	assert.Equal(t, int64(1), args[0])
	assert.Equal(t, tenantId, args[1])
}

func TestTenantConditionBuilder_AppendTenantConditions_WithTableAlias(t *testing.T) {
	tenantId := "test-tenant-010"
	scope := NewTenantScope(tenantId)
	builder := NewTenantConditionBuilder(scope)
	
	initialConditions := []string{"`id` = ?"}
	initialArgs := []interface{}{int64(1)}
	
	conditions, args := builder.AppendTenantConditions(initialConditions, initialArgs, "t")
	
	assert.Len(t, conditions, 3)
	assert.Contains(t, conditions, "`id` = ?")
	assert.Contains(t, conditions, "`deleted` = 0")
	assert.Contains(t, conditions, "`t`.`tenant_id` = ?")
	assert.Len(t, args, 2)
	assert.Equal(t, int64(1), args[0])
	assert.Equal(t, tenantId, args[1])
}

func TestBuildTenantInsertQuery(t *testing.T) {
	query := BuildTenantInsertQuery("test_table", "col1, col2, col3", "?, ?, ?")
	
	expected := "INSERT INTO test_table (col1, col2, col3) VALUES (?, ?, ?)"
	assert.Equal(t, expected, query)
}

func TestBuildTenantUpdateQuery_NoAdditionalConditions(t *testing.T) {
	query := BuildTenantUpdateQuery("test_table", "`col1` = ?, `col2` = ?")
	
	expected := "UPDATE test_table SET `col1` = ?, `col2` = ? WHERE `deleted` = 0"
	assert.Equal(t, expected, query)
}

func TestBuildTenantUpdateQuery_WithAdditionalConditions(t *testing.T) {
	query := BuildTenantUpdateQuery("test_table", "`col1` = ?", "`id` = ?")
	
	expected := "UPDATE test_table SET `col1` = ? WHERE `deleted` = 0 AND `id` = ?"
	assert.Equal(t, expected, query)
}

func TestBuildTenantUpdateQuery_WithMultipleAdditionalConditions(t *testing.T) {
	query := BuildTenantUpdateQuery("test_table", "`col1` = ?", "`id` = ?", "`status` = ?")
	
	expected := "UPDATE test_table SET `col1` = ? WHERE `deleted` = 0 AND `id` = ? AND `status` = ?"
	assert.Equal(t, expected, query)
}

func TestBuildTenantDeleteQuery_NoAdditionalConditions(t *testing.T) {
	query := BuildTenantDeleteQuery("test_table")
	
	expected := "UPDATE test_table SET `deleted` = 1, `updated_at` = NOW() WHERE `deleted` = 0"
	assert.Equal(t, expected, query)
}

func TestBuildTenantDeleteQuery_WithAdditionalConditions(t *testing.T) {
	query := BuildTenantDeleteQuery("test_table", "`id` = ?")
	
	expected := "UPDATE test_table SET `deleted` = 1, `updated_at` = NOW() WHERE `deleted` = 0 AND `id` = ?"
	assert.Equal(t, expected, query)
}

func TestBuildTenantDeleteQuery_WithMultipleAdditionalConditions(t *testing.T) {
	query := BuildTenantDeleteQuery("test_table", "`id` = ?", "`tenant_id` = ?")
	
	expected := "UPDATE test_table SET `deleted` = 1, `updated_at` = NOW() WHERE `deleted` = 0 AND `id` = ? AND `tenant_id` = ?"
	assert.Equal(t, expected, query)
}
