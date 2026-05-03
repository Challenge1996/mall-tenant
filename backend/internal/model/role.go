package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ RoleModel = (*customRoleModel)(nil)

type (
	RoleModel interface {
		Insert(ctx context.Context, data *Role) (sql.Result, error)
		FindOne(ctx context.Context, id int64) (*Role, error)
		Update(ctx context.Context, data *Role) error
		Delete(ctx context.Context, id int64) error
		FindList(ctx context.Context, page, pageSize int64, roleName string, status *int64, scope *TenantScope) ([]*Role, int64, error)
		FindOneWithTenantScope(ctx context.Context, id int64, scope *TenantScope) (*Role, error)
		DeleteWithTenantScope(ctx context.Context, id int64, scope *TenantScope) error
		UpdateWithTenantScope(ctx context.Context, data *Role, scope *TenantScope) error
		FindByRoleCode(ctx context.Context, tenantId, roleCode string) (*Role, error)
	}

	Role struct {
		Id          int64     `db:"id"`
		TenantId    string    `db:"tenant_id"`
		RoleName    string    `db:"role_name"`
		RoleCode    string    `db:"role_code"`
		Description string    `db:"description"`
		IsSystem    int64     `db:"is_system"`
		Status      int64     `db:"status"`
		Deleted     int64     `db:"deleted"`
		CreatedAt   time.Time `db:"created_at"`
		UpdatedAt   time.Time `db:"updated_at"`
	}

	customRoleModel struct {
		*defaultRoleModel
	}
)

const (
	roleRows = "`id`, `tenant_id`, `role_name`, `role_code`, `description`, `is_system`, `status`, `deleted`, `created_at`, `updated_at`"
)

type defaultRoleModel struct {
	conn  sqlx.SqlConn
	table string
}

func newDefaultRoleModel(conn sqlx.SqlConn, table string) *defaultRoleModel {
	return &defaultRoleModel{
		conn:  conn,
		table: table,
	}
}

func NewRoleModel(conn sqlx.SqlConn) RoleModel {
	return &customRoleModel{
		newDefaultRoleModel(conn, "role"),
	}
}

func (m *defaultRoleModel) Insert(ctx context.Context, data *Role) (sql.Result, error) {
	query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", m.table, roleRows)
	return m.conn.ExecCtx(ctx, query, data.Id, data.TenantId, data.RoleName, data.RoleCode, data.Description, data.IsSystem, data.Status, data.Deleted, data.CreatedAt, data.UpdatedAt)
}

func (m *defaultRoleModel) FindOne(ctx context.Context, id int64) (*Role, error) {
	query := fmt.Sprintf("select %s from %s where `id` = ? and `deleted` = 0 limit 1", roleRows, m.table)
	var resp Role
	err := m.conn.QueryRowCtx(ctx, &resp, query, id)
	switch err {
	case nil:
		return &resp, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *defaultRoleModel) Update(ctx context.Context, data *Role) error {
	query := fmt.Sprintf("update %s set `role_name` = ?, `role_code` = ?, `description` = ?, `status` = ?, `updated_at` = ? where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, data.RoleName, data.RoleCode, data.Description, data.Status, time.Now(), data.Id)
	return err
}

func (m *defaultRoleModel) Delete(ctx context.Context, id int64) error {
	query := fmt.Sprintf("update %s set `deleted` = 1, `updated_at` = ? where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, time.Now(), id)
	return err
}

func (m *customRoleModel) FindList(ctx context.Context, page, pageSize int64, roleName string, status *int64, scope *TenantScope) ([]*Role, int64, error) {
	var conditions []string
	var args []interface{}

	conditions = append(conditions, "`deleted` = 0")

	if !scope.IsPlatformAdmin() {
		conditions = append(conditions, "`tenant_id` = ?")
		args = append(args, scope.GetTenantId())
	} else {
		conditions = append(conditions, "`tenant_id` = ''")
	}

	if roleName != "" {
		conditions = append(conditions, "`role_name` like ?")
		args = append(args, "%"+roleName+"%")
	}

	if status != nil {
		conditions = append(conditions, "`status` = ?")
		args = append(args, *status)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "where "
		for i, cond := range conditions {
			if i > 0 {
				whereClause += " and "
			}
			whereClause += cond
		}
	}

	countQuery := fmt.Sprintf("select count(*) from %s %s", m.table, whereClause)
	var total int64
	err := m.conn.QueryRowCtx(ctx, &total, countQuery, args...)
	if err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []*Role{}, 0, nil
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf("select %s from %s %s order by `created_at` desc limit ? offset ?", roleRows, m.table, whereClause)
	args = append(args, pageSize, offset)

	var resp []*Role
	err = m.conn.QueryRowsCtx(ctx, &resp, query, args...)
	switch err {
	case nil:
		return resp, total, nil
	case sqlc.ErrNotFound:
		return []*Role{}, 0, nil
	default:
		return nil, 0, err
	}
}

func (m *customRoleModel) FindOneWithTenantScope(ctx context.Context, id int64, scope *TenantScope) (*Role, error) {
	var conditions []string
	var args []interface{}

	conditions = append(conditions, "`id` = ?")
	args = append(args, id)

	conditions = append(conditions, "`deleted` = 0")

	if !scope.IsPlatformAdmin() {
		conditions = append(conditions, "`tenant_id` = ?")
		args = append(args, scope.GetTenantId())
	} else {
		conditions = append(conditions, "`tenant_id` = ''")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "where "
		for i, cond := range conditions {
			if i > 0 {
				whereClause += " and "
			}
			whereClause += cond
		}
	}

	query := fmt.Sprintf("select %s from %s %s limit 1", roleRows, m.table, whereClause)
	var resp Role
	err := m.conn.QueryRowCtx(ctx, &resp, query, args...)
	switch err {
	case nil:
		return &resp, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *customRoleModel) DeleteWithTenantScope(ctx context.Context, id int64, scope *TenantScope) error {
	var conditions []string
	var args []interface{}

	conditions = append(conditions, "`id` = ?")
	args = append(args, id)

	conditions = append(conditions, "`is_system` = 0")

	if !scope.IsPlatformAdmin() {
		conditions = append(conditions, "`tenant_id` = ?")
		args = append(args, scope.GetTenantId())
	} else {
		conditions = append(conditions, "`tenant_id` = ''")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "where "
		for i, cond := range conditions {
			if i > 0 {
				whereClause += " and "
			}
			whereClause += cond
		}
	}

	query := fmt.Sprintf("update %s set `deleted` = 1, `updated_at` = ? %s", m.table, whereClause)
	args = append([]interface{}{time.Now()}, args...)
	_, err := m.conn.ExecCtx(ctx, query, args...)
	return err
}

func (m *customRoleModel) UpdateWithTenantScope(ctx context.Context, data *Role, scope *TenantScope) error {
	var conditions []string
	var args []interface{}

	setClause := "`role_name` = ?, `role_code` = ?, `description` = ?, `status` = ?, `updated_at` = ?"
	args = append(args, data.RoleName, data.RoleCode, data.Description, data.Status, time.Now())

	conditions = append(conditions, "`id` = ?")
	args = append(args, data.Id)

	if !scope.IsPlatformAdmin() {
		conditions = append(conditions, "`tenant_id` = ?")
		args = append(args, scope.GetTenantId())
	} else {
		conditions = append(conditions, "`tenant_id` = ''")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "where "
		for i, cond := range conditions {
			if i > 0 {
				whereClause += " and "
			}
			whereClause += cond
		}
	}

	query := fmt.Sprintf("update %s set %s %s", m.table, setClause, whereClause)
	_, err := m.conn.ExecCtx(ctx, query, args...)
	return err
}

func (m *customRoleModel) FindByRoleCode(ctx context.Context, tenantId, roleCode string) (*Role, error) {
	var conditions []string
	var args []interface{}

	conditions = append(conditions, "`role_code` = ?")
	args = append(args, roleCode)

	conditions = append(conditions, "`deleted` = 0")

	if tenantId == "" {
		conditions = append(conditions, "`tenant_id` = ''")
	} else {
		conditions = append(conditions, "`tenant_id` = ?")
		args = append(args, tenantId)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "where "
		for i, cond := range conditions {
			if i > 0 {
				whereClause += " and "
			}
			whereClause += cond
		}
	}

	query := fmt.Sprintf("select %s from %s %s limit 1", roleRows, m.table, whereClause)
	var resp Role
	err := m.conn.QueryRowCtx(ctx, &resp, query, args...)
	switch err {
	case nil:
		return &resp, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}
