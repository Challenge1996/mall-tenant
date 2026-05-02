package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type BaseModel struct {
	Id         int64     `db:"id"`
	TenantId   string    `db:"tenant_id"`
	Deleted    int64     `db:"deleted"`
	CreatedAt  time.Time `db:"created_at"`
	UpdatedAt  time.Time `db:"updated_at"`
}

type TenantScope struct {
	tenantId string
}

func NewTenantScope(tenantId string) *TenantScope {
	return &TenantScope{
		tenantId: tenantId,
	}
}

func (ts *TenantScope) GetTenantId() string {
	return ts.tenantId
}

func (ts *TenantScope) IsPlatformAdmin() bool {
	return ts.tenantId == ""
}

func GetTenantIdFromContext(ctx context.Context) string {
	tenantId, ok := ctx.Value("tenantId").(string)
	if !ok {
		return ""
	}
	return tenantId
}

func GetTenantScopeFromContext(ctx context.Context) *TenantScope {
	tenantId := GetTenantIdFromContext(ctx)
	return NewTenantScope(tenantId)
}

type TenantConditionBuilder struct {
	scope *TenantScope
}

func NewTenantConditionBuilder(scope *TenantScope) *TenantConditionBuilder {
	return &TenantConditionBuilder{
		scope: scope,
	}
}

func (tcb *TenantConditionBuilder) BuildWhereClause(tableAlias string) (string, []interface{}) {
	var conditions []string
	var args []interface{}

	conditions = append(conditions, "`deleted` = 0")

	if !tcb.scope.IsPlatformAdmin() {
		if tableAlias != "" {
			conditions = append(conditions, fmt.Sprintf("`%s`.`tenant_id` = ?", tableAlias))
		} else {
			conditions = append(conditions, "`tenant_id` = ?")
		}
		args = append(args, tcb.scope.GetTenantId())
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE "
		for i, cond := range conditions {
			if i > 0 {
				whereClause += " AND "
			}
			whereClause += cond
		}
	}

	return whereClause, args
}

func (tcb *TenantConditionBuilder) AppendTenantConditions(conditions []string, args []interface{}, tableAlias string) ([]string, []interface{}) {
	conditions = append(conditions, "`deleted` = 0")

	if !tcb.scope.IsPlatformAdmin() {
		if tableAlias != "" {
			conditions = append(conditions, fmt.Sprintf("`%s`.`tenant_id` = ?", tableAlias))
		} else {
			conditions = append(conditions, "`tenant_id` = ?")
		}
		args = append(args, tcb.scope.GetTenantId())
	}

	return conditions, args
}

func BuildTenantInsertQuery(table string, columns string, values string) string {
	return fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", table, columns, values)
}

func BuildTenantUpdateQuery(table string, setClause string, additionalConditions ...string) string {
	conditions := append([]string{"`deleted` = 0"}, additionalConditions...)
	
	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE "
		for i, cond := range conditions {
			if i > 0 {
				whereClause += " AND "
			}
			whereClause += cond
		}
	}

	return fmt.Sprintf("UPDATE %s SET %s%s", table, setClause, whereClause)
}

func BuildTenantDeleteQuery(table string, additionalConditions ...string) string {
	conditions := append([]string{"`deleted` = 0"}, additionalConditions...)
	
	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE "
		for i, cond := range conditions {
			if i > 0 {
				whereClause += " AND "
			}
			whereClause += cond
		}
	}

	return fmt.Sprintf("UPDATE %s SET `deleted` = 1, `updated_at` = NOW()%s", table, whereClause)
}

type defaultTenantBaseModel struct {
	conn  sqlx.SqlConn
	table string
}

func newDefaultTenantBaseModel(conn sqlx.SqlConn, table string) *defaultTenantBaseModel {
	return &defaultTenantBaseModel{
		conn:  conn,
		table: table,
	}
}

func (m *defaultTenantBaseModel) softDelete(ctx context.Context, id int64, scope *TenantScope) error {
	query := BuildTenantDeleteQuery(m.table, "`id` = ?")
	
	var args []interface{}
	args = append(args, id)
	
	if !scope.IsPlatformAdmin() {
		query = BuildTenantDeleteQuery(m.table, "`id` = ?", "`tenant_id` = ?")
		args = append(args, scope.GetTenantId())
	}

	_, err := m.conn.ExecCtx(ctx, query, args...)
	return err
}

func (m *defaultTenantBaseModel) findOneById(ctx context.Context, id int64, scope *TenantScope, dest interface{}, columns string) error {
	var conditions []string
	var args []interface{}

	conditions = append(conditions, "`id` = ?")
	args = append(args, id)

	conditions, args = NewTenantConditionBuilder(scope).AppendTenantConditions(conditions, args, "")

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE "
		for i, cond := range conditions {
			if i > 0 {
				whereClause += " AND "
			}
			whereClause += cond
		}
	}

	query := fmt.Sprintf("SELECT %s FROM %s%s LIMIT 1", columns, m.table, whereClause)
	return m.conn.QueryRowCtx(ctx, dest, query, args...)
}

func (m *defaultTenantBaseModel) insert(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	return m.conn.ExecCtx(ctx, query, args...)
}

func (m *defaultTenantBaseModel) update(ctx context.Context, query string, args ...interface{}) error {
	_, err := m.conn.ExecCtx(ctx, query, args...)
	return err
}

func (m *defaultTenantBaseModel) queryRows(ctx context.Context, query string, dest interface{}, args ...interface{}) error {
	return m.conn.QueryRowsCtx(ctx, dest, query, args...)
}

func (m *defaultTenantBaseModel) queryRow(ctx context.Context, query string, dest interface{}, args ...interface{}) error {
	return m.conn.QueryRowCtx(ctx, dest, query, args...)
}
