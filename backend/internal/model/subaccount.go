package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ SubAccountModel = (*customSubAccountModel)(nil)

type (
	SubAccountModel interface {
		Insert(ctx context.Context, data *SubAccount) (sql.Result, error)
		FindOne(ctx context.Context, id int64) (*SubAccount, error)
		Update(ctx context.Context, data *SubAccount) error
		Delete(ctx context.Context, id int64) error
		FindOneByUsername(ctx context.Context, tenantId, username string) (*SubAccount, error)
		FindList(ctx context.Context, page, pageSize int64, username, phone string, status *int64, scope *TenantScope) ([]*SubAccount, int64, error)
		FindOneWithTenantScope(ctx context.Context, id int64, scope *TenantScope) (*SubAccount, error)
		DeleteWithTenantScope(ctx context.Context, id int64, scope *TenantScope) error
		UpdateWithTenantScope(ctx context.Context, data *SubAccount, scope *TenantScope) error
		UpdateStatus(ctx context.Context, id int64, status int64, scope *TenantScope) error
		AssignRole(ctx context.Context, id int64, roleId *int64, scope *TenantScope) error
		UpdateLoginInfo(ctx context.Context, id int64, loginTime time.Time, loginIP string) error
		UpdatePassword(ctx context.Context, id int64, password string) error
	}

	SubAccount struct {
		Id           int64        `db:"id"`
		TenantId     string       `db:"tenant_id"`
		Username     string       `db:"username"`
		Password     string       `db:"password"`
		Nickname     sql.NullString `db:"nickname"`
		Avatar       sql.NullString `db:"avatar"`
		Phone        sql.NullString `db:"phone"`
		Email        sql.NullString `db:"email"`
		RoleId       sql.NullInt64  `db:"role_id"`
		Status       int64        `db:"status"`
		LastLoginAt  sql.NullTime   `db:"last_login_at"`
		LastLoginIp  sql.NullString `db:"last_login_ip"`
		Deleted      int64        `db:"deleted"`
		CreatedAt    time.Time    `db:"created_at"`
		UpdatedAt    time.Time    `db:"updated_at"`
	}

	customSubAccountModel struct {
		*defaultSubAccountModel
	}
)

const (
	subAccountRows = "`id`, `tenant_id`, `username`, `password`, `nickname`, `avatar`, `phone`, `email`, `role_id`, `status`, `last_login_at`, `last_login_ip`, `deleted`, `created_at`, `updated_at`"
)

type defaultSubAccountModel struct {
	conn  sqlx.SqlConn
	table string
}

func newDefaultSubAccountModel(conn sqlx.SqlConn, table string) *defaultSubAccountModel {
	return &defaultSubAccountModel{
		conn:  conn,
		table: table,
	}
}

func NewSubAccountModel(conn sqlx.SqlConn) SubAccountModel {
	return &customSubAccountModel{
		newDefaultSubAccountModel(conn, "sub_account"),
	}
}

func (m *defaultSubAccountModel) Insert(ctx context.Context, data *SubAccount) (sql.Result, error) {
	query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", m.table, subAccountRows)
	return m.conn.ExecCtx(ctx, query, data.Id, data.TenantId, data.Username, data.Password, data.Nickname, data.Avatar, data.Phone, data.Email, data.RoleId, data.Status, data.LastLoginAt, data.LastLoginIp, data.Deleted, data.CreatedAt, data.UpdatedAt)
}

func (m *defaultSubAccountModel) FindOne(ctx context.Context, id int64) (*SubAccount, error) {
	query := fmt.Sprintf("select %s from %s where `id` = ? and `deleted` = 0 limit 1", subAccountRows, m.table)
	var resp SubAccount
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

func (m *defaultSubAccountModel) Update(ctx context.Context, data *SubAccount) error {
	query := fmt.Sprintf("update %s set `nickname` = ?, `avatar` = ?, `phone` = ?, `email` = ?, `role_id` = ?, `status` = ?, `updated_at` = ? where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, data.Nickname, data.Avatar, data.Phone, data.Email, data.RoleId, data.Status, time.Now(), data.Id)
	return err
}

func (m *defaultSubAccountModel) Delete(ctx context.Context, id int64) error {
	query := fmt.Sprintf("update %s set `deleted` = 1, `updated_at` = ? where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, time.Now(), id)
	return err
}

func (m *customSubAccountModel) FindOneByUsername(ctx context.Context, tenantId, username string) (*SubAccount, error) {
	query := fmt.Sprintf("select %s from %s where `tenant_id` = ? and `username` = ? and `deleted` = 0 limit 1", subAccountRows, m.table)
	var resp SubAccount
	err := m.conn.QueryRowCtx(ctx, &resp, query, tenantId, username)
	switch err {
	case nil:
		return &resp, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *customSubAccountModel) FindList(ctx context.Context, page, pageSize int64, username, phone string, status *int64, scope *TenantScope) ([]*SubAccount, int64, error) {
	var conditions []string
	var args []interface{}

	conditions = append(conditions, "`deleted` = 0")

	if !scope.IsPlatformAdmin() {
		conditions = append(conditions, "`tenant_id` = ?")
		args = append(args, scope.GetTenantId())
	}

	if username != "" {
		conditions = append(conditions, "`username` like ?")
		args = append(args, "%"+username+"%")
	}

	if phone != "" {
		conditions = append(conditions, "`phone` like ?")
		args = append(args, "%"+phone+"%")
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
		return []*SubAccount{}, 0, nil
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf("select %s from %s %s order by `created_at` desc limit ? offset ?", subAccountRows, m.table, whereClause)
	args = append(args, pageSize, offset)

	var resp []*SubAccount
	err = m.conn.QueryRowsCtx(ctx, &resp, query, args...)
	switch err {
	case nil:
		return resp, total, nil
	case sqlc.ErrNotFound:
		return []*SubAccount{}, 0, nil
	default:
		return nil, 0, err
	}
}

func (m *customSubAccountModel) FindOneWithTenantScope(ctx context.Context, id int64, scope *TenantScope) (*SubAccount, error) {
	var conditions []string
	var args []interface{}

	conditions = append(conditions, "`id` = ?")
	args = append(args, id)

	conditions = append(conditions, "`deleted` = 0")

	if !scope.IsPlatformAdmin() {
		conditions = append(conditions, "`tenant_id` = ?")
		args = append(args, scope.GetTenantId())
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

	query := fmt.Sprintf("select %s from %s %s limit 1", subAccountRows, m.table, whereClause)
	var resp SubAccount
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

func (m *customSubAccountModel) DeleteWithTenantScope(ctx context.Context, id int64, scope *TenantScope) error {
	var conditions []string
	var args []interface{}

	conditions = append(conditions, "`id` = ?")
	args = append(args, id)

	if !scope.IsPlatformAdmin() {
		conditions = append(conditions, "`tenant_id` = ?")
		args = append(args, scope.GetTenantId())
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

func (m *customSubAccountModel) UpdateWithTenantScope(ctx context.Context, data *SubAccount, scope *TenantScope) error {
	var conditions []string
	var args []interface{}

	setClause := "`nickname` = ?, `avatar` = ?, `phone` = ?, `email` = ?, `updated_at` = ?"
	args = append(args, data.Nickname, data.Avatar, data.Phone, data.Email, time.Now())

	conditions = append(conditions, "`id` = ?")
	args = append(args, data.Id)

	if !scope.IsPlatformAdmin() {
		conditions = append(conditions, "`tenant_id` = ?")
		args = append(args, scope.GetTenantId())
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

func (m *customSubAccountModel) UpdateStatus(ctx context.Context, id int64, status int64, scope *TenantScope) error {
	var conditions []string
	var args []interface{}

	setClause := "`status` = ?, `updated_at` = ?"
	args = append(args, status, time.Now())

	conditions = append(conditions, "`id` = ?")
	args = append(args, id)

	if !scope.IsPlatformAdmin() {
		conditions = append(conditions, "`tenant_id` = ?")
		args = append(args, scope.GetTenantId())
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

func (m *customSubAccountModel) AssignRole(ctx context.Context, id int64, roleId *int64, scope *TenantScope) error {
	var conditions []string
	var args []interface{}

	setClause := "`role_id` = ?, `updated_at` = ?"
	if roleId == nil {
		args = append(args, nil, time.Now())
	} else {
		args = append(args, *roleId, time.Now())
	}

	conditions = append(conditions, "`id` = ?")
	args = append(args, id)

	if !scope.IsPlatformAdmin() {
		conditions = append(conditions, "`tenant_id` = ?")
		args = append(args, scope.GetTenantId())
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

func (m *customSubAccountModel) UpdateLoginInfo(ctx context.Context, id int64, loginTime time.Time, loginIP string) error {
	query := fmt.Sprintf("update %s set `last_login_at` = ?, `last_login_ip` = ?, `updated_at` = ? where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, loginTime, loginIP, time.Now(), id)
	return err
}

func (m *customSubAccountModel) UpdatePassword(ctx context.Context, id int64, password string) error {
	query := fmt.Sprintf("update %s set `password` = ?, `updated_at` = ? where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, password, time.Now(), id)
	return err
}
