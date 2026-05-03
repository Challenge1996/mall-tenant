package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ RolePermissionModel = (*customRolePermissionModel)(nil)

type (
	RolePermissionModel interface {
		Insert(ctx context.Context, data *RolePermission) (sql.Result, error)
		Delete(ctx context.Context, id int64) error
		FindByRoleId(ctx context.Context, roleId int64) ([]*RolePermission, error)
		FindPermissionIdsByRoleId(ctx context.Context, roleId int64) ([]int64, error)
		DeleteByRoleId(ctx context.Context, roleId int64) error
		BatchInsert(ctx context.Context, roleId int64, permissionIds []int64) error
		ReplacePermissions(ctx context.Context, roleId int64, permissionIds []int64) error
	}

	RolePermission struct {
		Id           int64     `db:"id"`
		RoleId       int64     `db:"role_id"`
		PermissionId int64     `db:"permission_id"`
		CreatedAt    time.Time `db:"created_at"`
	}

	customRolePermissionModel struct {
		*defaultRolePermissionModel
	}
)

const (
	rolePermissionRows = "`id`, `role_id`, `permission_id`, `created_at`"
)

type defaultRolePermissionModel struct {
	conn  sqlx.SqlConn
	table string
}

func newDefaultRolePermissionModel(conn sqlx.SqlConn, table string) *defaultRolePermissionModel {
	return &defaultRolePermissionModel{
		conn:  conn,
		table: table,
	}
}

func NewRolePermissionModel(conn sqlx.SqlConn) RolePermissionModel {
	return &customRolePermissionModel{
		newDefaultRolePermissionModel(conn, "role_permission"),
	}
}

func (m *defaultRolePermissionModel) Insert(ctx context.Context, data *RolePermission) (sql.Result, error) {
	query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?)", m.table, rolePermissionRows)
	return m.conn.ExecCtx(ctx, query, data.Id, data.RoleId, data.PermissionId, data.CreatedAt)
}

func (m *defaultRolePermissionModel) Delete(ctx context.Context, id int64) error {
	query := fmt.Sprintf("delete from %s where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, id)
	return err
}

func (m *customRolePermissionModel) FindByRoleId(ctx context.Context, roleId int64) ([]*RolePermission, error) {
	query := fmt.Sprintf("select %s from %s where `role_id` = ?", rolePermissionRows, m.table)
	var resp []*RolePermission
	err := m.conn.QueryRowsCtx(ctx, &resp, query, roleId)
	switch err {
	case nil:
		return resp, nil
	case sqlc.ErrNotFound:
		return []*RolePermission{}, nil
	default:
		return nil, err
	}
}

func (m *customRolePermissionModel) FindPermissionIdsByRoleId(ctx context.Context, roleId int64) ([]int64, error) {
	query := fmt.Sprintf("select `permission_id` from %s where `role_id` = ?", m.table)
	var ids []int64
	err := m.conn.QueryRowsCtx(ctx, &ids, query, roleId)
	switch err {
	case nil:
		return ids, nil
	case sqlc.ErrNotFound:
		return []int64{}, nil
	default:
		return nil, err
	}
}

func (m *customRolePermissionModel) DeleteByRoleId(ctx context.Context, roleId int64) error {
	query := fmt.Sprintf("delete from %s where `role_id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, roleId)
	return err
}

func (m *customRolePermissionModel) BatchInsert(ctx context.Context, roleId int64, permissionIds []int64) error {
	if len(permissionIds) == 0 {
		return nil
	}

	valueStrings := make([]string, 0, len(permissionIds))
	valueArgs := make([]interface{}, 0, len(permissionIds)*2)
	now := time.Now()

	for _, permissionId := range permissionIds {
		valueStrings = append(valueStrings, "(?, ?, ?)")
		valueArgs = append(valueArgs, roleId, permissionId, now)
	}

	query := fmt.Sprintf("insert into %s (`role_id`, `permission_id`, `created_at`) values %s", m.table, joinStrings(valueStrings, ","))
	_, err := m.conn.ExecCtx(ctx, query, valueArgs...)
	return err
}

func (m *customRolePermissionModel) ReplacePermissions(ctx context.Context, roleId int64, permissionIds []int64) error {
	err := m.conn.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		deleteQuery := fmt.Sprintf("delete from %s where `role_id` = ?", m.table)
		_, err := session.ExecCtx(ctx, deleteQuery, roleId)
		if err != nil {
			return err
		}

		if len(permissionIds) == 0 {
			return nil
		}

		valueStrings := make([]string, 0, len(permissionIds))
		valueArgs := make([]interface{}, 0, len(permissionIds)*2)
		now := time.Now()

		for _, permissionId := range permissionIds {
			valueStrings = append(valueStrings, "(?, ?, ?)")
			valueArgs = append(valueArgs, roleId, permissionId, now)
		}

		insertQuery := fmt.Sprintf("insert into %s (`role_id`, `permission_id`, `created_at`) values %s", m.table, joinStrings(valueStrings, ","))
		_, err = session.ExecCtx(ctx, insertQuery, valueArgs...)
		return err
	})

	return err
}
