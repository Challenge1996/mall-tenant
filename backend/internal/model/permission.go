package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ PermissionModel = (*customPermissionModel)(nil)

type (
	PermissionModel interface {
		Insert(ctx context.Context, data *Permission) (sql.Result, error)
		FindOne(ctx context.Context, id int64) (*Permission, error)
		Update(ctx context.Context, data *Permission) error
		Delete(ctx context.Context, id int64) error
		FindAll(ctx context.Context) ([]*Permission, error)
		FindByType(ctx context.Context, permissionType int64) ([]*Permission, error)
		FindByParentId(ctx context.Context, parentId int64) ([]*Permission, error)
		FindByIds(ctx context.Context, ids []int64) ([]*Permission, error)
		FindMenuTree(ctx context.Context) ([]*Permission, error)
	}

	Permission struct {
		Id             int64     `db:"id"`
		PermissionName string    `db:"permission_name"`
		PermissionCode string    `db:"permission_code"`
		PermissionType int64     `db:"permission_type"`
		ParentId       int64     `db:"parent_id"`
		Path           string    `db:"path"`
		Component      string    `db:"component"`
		Icon           string    `db:"icon"`
		Sort           int64     `db:"sort"`
		Status         int64     `db:"status"`
		Deleted        int64     `db:"deleted"`
		CreatedAt      time.Time `db:"created_at"`
		UpdatedAt      time.Time `db:"updated_at"`
	}

	customPermissionModel struct {
		*defaultPermissionModel
	}
)

const (
	permissionRows = "`id`, `permission_name`, `permission_code`, `permission_type`, `parent_id`, `path`, `component`, `icon`, `sort`, `status`, `deleted`, `created_at`, `updated_at`"
)

const (
	PermissionTypeMenu = 1
	PermissionTypeApi  = 2
)

type defaultPermissionModel struct {
	conn  sqlx.SqlConn
	table string
}

func newDefaultPermissionModel(conn sqlx.SqlConn, table string) *defaultPermissionModel {
	return &defaultPermissionModel{
		conn:  conn,
		table: table,
	}
}

func NewPermissionModel(conn sqlx.SqlConn) PermissionModel {
	return &customPermissionModel{
		newDefaultPermissionModel(conn, "permission"),
	}
}

func (m *defaultPermissionModel) Insert(ctx context.Context, data *Permission) (sql.Result, error) {
	query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", m.table, permissionRows)
	return m.conn.ExecCtx(ctx, query, data.Id, data.PermissionName, data.PermissionCode, data.PermissionType, data.ParentId, data.Path, data.Component, data.Icon, data.Sort, data.Status, data.Deleted, data.CreatedAt, data.UpdatedAt)
}

func (m *defaultPermissionModel) FindOne(ctx context.Context, id int64) (*Permission, error) {
	query := fmt.Sprintf("select %s from %s where `id` = ? and `deleted` = 0 limit 1", permissionRows, m.table)
	var resp Permission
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

func (m *defaultPermissionModel) Update(ctx context.Context, data *Permission) error {
	query := fmt.Sprintf("update %s set `permission_name` = ?, `permission_code` = ?, `permission_type` = ?, `parent_id` = ?, `path` = ?, `component` = ?, `icon` = ?, `sort` = ?, `status` = ?, `updated_at` = ? where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, data.PermissionName, data.PermissionCode, data.PermissionType, data.ParentId, data.Path, data.Component, data.Icon, data.Sort, data.Status, time.Now(), data.Id)
	return err
}

func (m *defaultPermissionModel) Delete(ctx context.Context, id int64) error {
	query := fmt.Sprintf("update %s set `deleted` = 1, `updated_at` = ? where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, time.Now(), id)
	return err
}

func (m *customPermissionModel) FindAll(ctx context.Context) ([]*Permission, error) {
	query := fmt.Sprintf("select %s from %s where `deleted` = 0 order by `sort` asc, `id` asc", permissionRows, m.table)
	var resp []*Permission
	err := m.conn.QueryRowsCtx(ctx, &resp, query)
	switch err {
	case nil:
		return resp, nil
	case sqlc.ErrNotFound:
		return []*Permission{}, nil
	default:
		return nil, err
	}
}

func (m *customPermissionModel) FindByType(ctx context.Context, permissionType int64) ([]*Permission, error) {
	query := fmt.Sprintf("select %s from %s where `deleted` = 0 and `permission_type` = ? order by `sort` asc, `id` asc", permissionRows, m.table)
	var resp []*Permission
	err := m.conn.QueryRowsCtx(ctx, &resp, query, permissionType)
	switch err {
	case nil:
		return resp, nil
	case sqlc.ErrNotFound:
		return []*Permission{}, nil
	default:
		return nil, err
	}
}

func (m *customPermissionModel) FindByParentId(ctx context.Context, parentId int64) ([]*Permission, error) {
	query := fmt.Sprintf("select %s from %s where `deleted` = 0 and `parent_id` = ? order by `sort` asc, `id` asc", permissionRows, m.table)
	var resp []*Permission
	err := m.conn.QueryRowsCtx(ctx, &resp, query, parentId)
	switch err {
	case nil:
		return resp, nil
	case sqlc.ErrNotFound:
		return []*Permission{}, nil
	default:
		return nil, err
	}
}

func (m *customPermissionModel) FindByIds(ctx context.Context, ids []int64) ([]*Permission, error) {
	if len(ids) == 0 {
		return []*Permission{}, nil
	}

	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf("select %s from %s where `deleted` = 0 and `id` in (%s) order by `sort` asc, `id` asc", permissionRows, m.table, joinStrings(placeholders, ","))
	var resp []*Permission
	err := m.conn.QueryRowsCtx(ctx, &resp, query, args...)
	switch err {
	case nil:
		return resp, nil
	case sqlc.ErrNotFound:
		return []*Permission{}, nil
	default:
		return nil, err
	}
}

func (m *customPermissionModel) FindMenuTree(ctx context.Context) ([]*Permission, error) {
	query := fmt.Sprintf("select %s from %s where `deleted` = 0 and `status` = 1 order by `sort` asc, `id` asc", permissionRows, m.table)
	var allPermissions []*Permission
	err := m.conn.QueryRowsCtx(ctx, &allPermissions, query)
	if err != nil && err != sqlc.ErrNotFound {
		return nil, err
	}

	return buildMenuTree(allPermissions, 0), nil
}

func buildMenuTree(permissions []*Permission, parentId int64) []*Permission {
	var tree []*Permission
	for _, p := range permissions {
		if p.ParentId == parentId {
			_ = buildMenuTree(permissions, p.Id)
			tree = append(tree, p)
		}
	}
	return tree
}

func joinStrings(strs []string, separator string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += separator + strs[i]
	}
	return result
}
