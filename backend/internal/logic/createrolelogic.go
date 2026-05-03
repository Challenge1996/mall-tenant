package logic

import (
	"context"
	"time"

	"mall-tenant/backend/internal/model"
	"mall-tenant/backend/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateRoleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateRoleLogic {
	return &CreateRoleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type CreateRoleReq struct {
	RoleName    string `json:"roleName"`
	RoleCode    string `json:"roleCode"`
	Description string `json:"description"`
}

type CreateRoleRespData struct {
	RoleId int64 `json:"roleId"`
}

type CreateRoleResp struct {
	Code    int                 `json:"code"`
	Message string              `json:"message"`
	Data    *CreateRoleRespData `json:"data"`
}

func (l *CreateRoleLogic) CreateRole(req *CreateRoleReq) (*CreateRoleResp, error) {
	scope := model.GetTenantScopeFromContext(l.ctx)
	tenantId := scope.GetTenantId()

	existingRole, err := l.svcCtx.RoleModel.FindByRoleCode(l.ctx, tenantId, req.RoleCode)
	if err != nil && err != model.ErrNotFound {
		l.Error("查询角色失败:", err)
		return &CreateRoleResp{
			Code:    500,
			Message: "创建失败，请稍后重试",
		}, nil
	}

	if existingRole != nil {
		return &CreateRoleResp{
			Code:    400,
			Message: "角色代码已存在",
		}, nil
	}

	now := time.Now()
	role := &model.Role{
		TenantId:    tenantId,
		RoleName:    req.RoleName,
		RoleCode:    req.RoleCode,
		Description: req.Description,
		IsSystem:    0,
		Status:      1,
		Deleted:     0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	result, err := l.svcCtx.RoleModel.Insert(l.ctx, role)
	if err != nil {
		l.Error("创建角色失败:", err)
		return &CreateRoleResp{
			Code:    500,
			Message: "创建失败，请稍后重试",
		}, nil
	}

	roleId, err := result.LastInsertId()
	if err != nil {
		l.Error("获取角色ID失败:", err)
		return &CreateRoleResp{
			Code:    500,
			Message: "创建失败，请稍后重试",
		}, nil
	}

	return &CreateRoleResp{
		Code:    200,
		Message: "创建成功",
		Data: &CreateRoleRespData{
			RoleId: roleId,
		},
	}, nil
}
