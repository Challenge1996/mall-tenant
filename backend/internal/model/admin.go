package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ AdminModel = (*customAdminModel)(nil)

type (
	AdminModel interface {
		Insert(ctx context.Context, data *Admin) (sql.Result, error)
		FindOne(ctx context.Context, id int64) (*Admin, error)
		FindOneByUsername(ctx context.Context, username string) (*Admin, error)
		Update(ctx context.Context, data *Admin) error
		Delete(ctx context.Context, id int64) error
		UpdateLoginInfo(ctx context.Context, id int64, loginTime time.Time, loginIP string) error
	}

	Admin struct {
		Id          int64          `db:"id"`
		Username    string         `db:"username"`
		Password    string         `db:"password"`
		Nickname    sql.NullString `db:"nickname"`
		Avatar      sql.NullString `db:"avatar"`
		Phone       sql.NullString `db:"phone"`
		Email       sql.NullString `db:"email"`
		RoleId      sql.NullInt64  `db:"role_id"`
		Status      int64          `db:"status"`
		LastLoginAt sql.NullTime   `db:"last_login_at"`
		LastLoginIp sql.NullString `db:"last_login_ip"`
		CreatedAt   time.Time      `db:"created_at"`
		UpdatedAt   time.Time      `db:"updated_at"`
	}

	customAdminModel struct {
		*defaultAdminModel
	}
)

const (
	adminRows = "`id`, `username`, `password`, `nickname`, `avatar`, `phone`, `email`, `role_id`, `status`, `last_login_at`, `last_login_ip`, `created_at`, `updated_at`"
)

type defaultAdminModel struct {
	conn  sqlx.SqlConn
	table string
}

func newDefaultAdminModel(conn sqlx.SqlConn, table string) *defaultAdminModel {
	return &defaultAdminModel{
		conn:  conn,
		table: table,
	}
}

func NewAdminModel(conn sqlx.SqlConn) AdminModel {
	return &customAdminModel{
		newDefaultAdminModel(conn, "admin"),
	}
}

func (m *defaultAdminModel) Insert(ctx context.Context, data *Admin) (sql.Result, error) {
	query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", m.table, adminRows)
	return m.conn.ExecCtx(ctx, query, data.Id, data.Username, data.Password, data.Nickname, data.Avatar, data.Phone, data.Email, data.RoleId, data.Status, data.LastLoginAt, data.LastLoginIp, data.CreatedAt, data.UpdatedAt)
}

func (m *defaultAdminModel) FindOne(ctx context.Context, id int64) (*Admin, error) {
	query := fmt.Sprintf("select %s from %s where `id` = ? limit 1", adminRows, m.table)
	var resp Admin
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

func (m *defaultAdminModel) FindOneByUsername(ctx context.Context, username string) (*Admin, error) {
	query := fmt.Sprintf("select %s from %s where `username` = ? limit 1", adminRows, m.table)
	var resp Admin
	err := m.conn.QueryRowCtx(ctx, &resp, query, username)
	switch err {
	case nil:
		return &resp, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *defaultAdminModel) Update(ctx context.Context, data *Admin) error {
	query := fmt.Sprintf("update %s set `password` = ?, `nickname` = ?, `avatar` = ?, `phone` = ?, `email` = ?, `status` = ?, `last_login_at` = ?, `last_login_ip` = ? where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, data.Password, data.Nickname, data.Avatar, data.Phone, data.Email, data.Status, data.LastLoginAt, data.LastLoginIp, data.Id)
	return err
}

func (m *defaultAdminModel) Delete(ctx context.Context, id int64) error {
	query := fmt.Sprintf("delete from %s where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, id)
	return err
}

func (m *customAdminModel) UpdateLoginInfo(ctx context.Context, id int64, loginTime time.Time, loginIP string) error {
	query := fmt.Sprintf("update %s set `last_login_at` = ?, `last_login_ip` = ? where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, loginTime, loginIP, id)
	return err
}

var ErrNotFound = sqlc.ErrNotFound
