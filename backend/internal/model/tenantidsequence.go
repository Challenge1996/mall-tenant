package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ TenantIdSequenceModel = (*customTenantIdSequenceModel)(nil)

type (
	TenantIdSequenceModel interface {
		NextSequence(ctx context.Context, prefix string) (int64, error)
	}

	TenantIdSequence struct {
		Id        int64  `db:"id"`
		Prefix    string `db:"prefix"`
		Sequence  int64  `db:"sequence"`
		CreatedAt string `db:"created_at"`
		UpdatedAt string `db:"updated_at"`
	}

	customTenantIdSequenceModel struct {
		*defaultTenantIdSequenceModel
	}
)

const (
	tenantIdSequenceRows = "`id`, `prefix`, `sequence`, `created_at`, `updated_at`"
)

type defaultTenantIdSequenceModel struct {
	conn  sqlx.SqlConn
	table string
}

func newDefaultTenantIdSequenceModel(conn sqlx.SqlConn, table string) *defaultTenantIdSequenceModel {
	return &defaultTenantIdSequenceModel{
		conn:  conn,
		table: table,
	}
}

func NewTenantIdSequenceModel(conn sqlx.SqlConn) TenantIdSequenceModel {
	return &customTenantIdSequenceModel{
		newDefaultTenantIdSequenceModel(conn, "tenant_id_sequence"),
	}
}

func (m *customTenantIdSequenceModel) NextSequence(ctx context.Context, prefix string) (int64, error) {
	var nextSeq int64
	
	err := m.conn.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		updateQuery := fmt.Sprintf("update %s set `sequence` = `sequence` + 1 where `prefix` = ?", m.table)
		_, err := session.ExecCtx(ctx, updateQuery, prefix)
		if err != nil {
			return err
		}
		
		selectQuery := fmt.Sprintf("select `sequence` from %s where `prefix` = ? limit 1", m.table)
		err = session.QueryRowCtx(ctx, &nextSeq, selectQuery, prefix)
		if err != nil {
			return err
		}
		
		return nil
	})
	
	if err != nil {
		return 0, err
	}
	
	return nextSeq, nil
}
