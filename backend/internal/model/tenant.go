package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ TenantModel = (*customTenantModel)(nil)

type (
	TenantModel interface {
		Insert(ctx context.Context, data *Tenant) (sql.Result, error)
		FindOne(ctx context.Context, id int64) (*Tenant, error)
		FindOneByTenantId(ctx context.Context, tenantId string) (*Tenant, error)
		Update(ctx context.Context, data *Tenant) error
		Delete(ctx context.Context, id int64) error
		FindList(ctx context.Context, page, pageSize int64, shopName, contactPhone string, shopStatus *int64) ([]*Tenant, int64, error)
		UpdateShopStatus(ctx context.Context, id int64, shopStatus int64) error
		FindOneWithTenantScope(ctx context.Context, id int64, scope *TenantScope) (*Tenant, error)
		FindListWithTenantScope(ctx context.Context, page, pageSize int64, shopName, contactPhone string, shopStatus *int64, scope *TenantScope) ([]*Tenant, int64, error)
		DeleteWithTenantScope(ctx context.Context, id int64, scope *TenantScope) error
		UpdateWithTenantScope(ctx context.Context, data *Tenant, scope *TenantScope) error
	}

	Tenant struct {
		Id              int64          `db:"id"`
		TenantId        string         `db:"tenant_id"`
		ShopName        string         `db:"shop_name"`
		ShopStatus      int64          `db:"shop_status"`
		ValidFrom       time.Time      `db:"valid_from"`
		ValidTo         time.Time      `db:"valid_to"`
		ContactName     string         `db:"contact_name"`
		ContactPhone    string         `db:"contact_phone"`
		ContactEmail    sql.NullString `db:"contact_email"`
		ShopAddress     sql.NullString `db:"shop_address"`
		BusinessLicense sql.NullString `db:"business_license"`
		ShopLogo        sql.NullString `db:"shop_logo"`
		Description     sql.NullString `db:"description"`
		Status          int64          `db:"status"`
		CreatedAt       time.Time      `db:"created_at"`
		UpdatedAt       time.Time      `db:"updated_at"`
	}

	customTenantModel struct {
		*defaultTenantModel
	}
)

const (
	tenantRows = "`id`, `tenant_id`, `shop_name`, `shop_status`, `valid_from`, `valid_to`, `contact_name`, `contact_phone`, `contact_email`, `shop_address`, `business_license`, `shop_logo`, `description`, `status`, `created_at`, `updated_at`"
)

type defaultTenantModel struct {
	conn  sqlx.SqlConn
	table string
}

func newDefaultTenantModel(conn sqlx.SqlConn, table string) *defaultTenantModel {
	return &defaultTenantModel{
		conn:  conn,
		table: table,
	}
}

func NewTenantModel(conn sqlx.SqlConn) TenantModel {
	return &customTenantModel{
		newDefaultTenantModel(conn, "tenant"),
	}
}

func (m *defaultTenantModel) Insert(ctx context.Context, data *Tenant) (sql.Result, error) {
	query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", m.table, tenantRows)
	return m.conn.ExecCtx(ctx, query, data.Id, data.TenantId, data.ShopName, data.ShopStatus, data.ValidFrom, data.ValidTo, data.ContactName, data.ContactPhone, data.ContactEmail, data.ShopAddress, data.BusinessLicense, data.ShopLogo, data.Description, data.Status, data.CreatedAt, data.UpdatedAt)
}

func (m *defaultTenantModel) FindOne(ctx context.Context, id int64) (*Tenant, error) {
	query := fmt.Sprintf("select %s from %s where `id` = ? and `status` = 1 limit 1", tenantRows, m.table)
	var resp Tenant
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

func (m *defaultTenantModel) FindOneByTenantId(ctx context.Context, tenantId string) (*Tenant, error) {
	query := fmt.Sprintf("select %s from %s where `tenant_id` = ? and `status` = 1 limit 1", tenantRows, m.table)
	var resp Tenant
	err := m.conn.QueryRowCtx(ctx, &resp, query, tenantId)
	switch err {
	case nil:
		return &resp, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *defaultTenantModel) Update(ctx context.Context, data *Tenant) error {
	query := fmt.Sprintf("update %s set `shop_name` = ?, `shop_status` = ?, `valid_from` = ?, `valid_to` = ?, `contact_name` = ?, `contact_phone` = ?, `contact_email` = ?, `shop_address` = ?, `business_license` = ?, `shop_logo` = ?, `description` = ? where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, data.ShopName, data.ShopStatus, data.ValidFrom, data.ValidTo, data.ContactName, data.ContactPhone, data.ContactEmail, data.ShopAddress, data.BusinessLicense, data.ShopLogo, data.Description, data.Id)
	return err
}

func (m *defaultTenantModel) Delete(ctx context.Context, id int64) error {
	query := fmt.Sprintf("update %s set `status` = 0 where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, id)
	return err
}

func (m *customTenantModel) FindList(ctx context.Context, page, pageSize int64, shopName, contactPhone string, shopStatus *int64) ([]*Tenant, int64, error) {
	var conditions []string
	var args []interface{}

	conditions = append(conditions, "`status` = 1")

	if shopName != "" {
		conditions = append(conditions, "`shop_name` like ?")
		args = append(args, "%"+shopName+"%")
	}

	if contactPhone != "" {
		conditions = append(conditions, "`contact_phone` like ?")
		args = append(args, "%"+contactPhone+"%")
	}

	if shopStatus != nil {
		conditions = append(conditions, "`shop_status` = ?")
		args = append(args, *shopStatus)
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
		return []*Tenant{}, 0, nil
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf("select %s from %s %s order by `created_at` desc limit ? offset ?", tenantRows, m.table, whereClause)
	args = append(args, pageSize, offset)

	var resp []*Tenant
	err = m.conn.QueryRowsCtx(ctx, &resp, query, args...)
	switch err {
	case nil:
		return resp, total, nil
	case sqlc.ErrNotFound:
		return []*Tenant{}, 0, nil
	default:
		return nil, 0, err
	}
}

func (m *customTenantModel) UpdateShopStatus(ctx context.Context, id int64, shopStatus int64) error {
	query := fmt.Sprintf("update %s set `shop_status` = ? where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, shopStatus, id)
	return err
}

func (m *customTenantModel) FindOneWithTenantScope(ctx context.Context, id int64, scope *TenantScope) (*Tenant, error) {
	var conditions []string
	var args []interface{}

	conditions = append(conditions, "`id` = ?")
	args = append(args, id)

	conditions = append(conditions, "`status` = 1")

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

	query := fmt.Sprintf("select %s from %s %s limit 1", tenantRows, m.table, whereClause)
	var resp Tenant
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

func (m *customTenantModel) FindListWithTenantScope(ctx context.Context, page, pageSize int64, shopName, contactPhone string, shopStatus *int64, scope *TenantScope) ([]*Tenant, int64, error) {
	var conditions []string
	var args []interface{}

	conditions = append(conditions, "`status` = 1")

	if !scope.IsPlatformAdmin() {
		conditions = append(conditions, "`tenant_id` = ?")
		args = append(args, scope.GetTenantId())
	}

	if shopName != "" {
		conditions = append(conditions, "`shop_name` like ?")
		args = append(args, "%"+shopName+"%")
	}

	if contactPhone != "" {
		conditions = append(conditions, "`contact_phone` like ?")
		args = append(args, "%"+contactPhone+"%")
	}

	if shopStatus != nil {
		conditions = append(conditions, "`shop_status` = ?")
		args = append(args, *shopStatus)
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
		return []*Tenant{}, 0, nil
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf("select %s from %s %s order by `created_at` desc limit ? offset ?", tenantRows, m.table, whereClause)
	args = append(args, pageSize, offset)

	var resp []*Tenant
	err = m.conn.QueryRowsCtx(ctx, &resp, query, args...)
	switch err {
	case nil:
		return resp, total, nil
	case sqlc.ErrNotFound:
		return []*Tenant{}, 0, nil
	default:
		return nil, 0, err
	}
}

func (m *customTenantModel) DeleteWithTenantScope(ctx context.Context, id int64, scope *TenantScope) error {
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

	query := fmt.Sprintf("update %s set `status` = 0 %s", m.table, whereClause)
	_, err := m.conn.ExecCtx(ctx, query, args...)
	return err
}

func (m *customTenantModel) UpdateWithTenantScope(ctx context.Context, data *Tenant, scope *TenantScope) error {
	var conditions []string
	var args []interface{}

	setClause := "`shop_name` = ?, `shop_status` = ?, `valid_from` = ?, `valid_to` = ?, `contact_name` = ?, `contact_phone` = ?, `contact_email` = ?, `shop_address` = ?, `business_license` = ?, `shop_logo` = ?, `description` = ?"
	args = append(args, data.ShopName, data.ShopStatus, data.ValidFrom, data.ValidTo, data.ContactName, data.ContactPhone, data.ContactEmail, data.ShopAddress, data.BusinessLicense, data.ShopLogo, data.Description)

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
