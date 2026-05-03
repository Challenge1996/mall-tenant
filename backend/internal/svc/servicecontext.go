package svc

import (
	"mall-tenant/backend/internal/config"
	"mall-tenant/backend/internal/model"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config               config.Config
	AdminModel           model.AdminModel
	TenantModel          model.TenantModel
	TenantIdSequenceModel model.TenantIdSequenceModel
	RoleModel            model.RoleModel
	PermissionModel      model.PermissionModel
	RolePermissionModel  model.RolePermissionModel
	SubAccountModel      model.SubAccountModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.MySQL.DataSource)
	return &ServiceContext{
		Config:               c,
		AdminModel:           model.NewAdminModel(conn),
		TenantModel:          model.NewTenantModel(conn),
		TenantIdSequenceModel: model.NewTenantIdSequenceModel(conn),
		RoleModel:            model.NewRoleModel(conn),
		PermissionModel:      model.NewPermissionModel(conn),
		RolePermissionModel:  model.NewRolePermissionModel(conn),
		SubAccountModel:      model.NewSubAccountModel(conn),
	}
}
