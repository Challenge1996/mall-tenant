package logic

import (
	"context"

	"mall-tenant/backend/internal/model"
	"mall-tenant/backend/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteTenantLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteTenantLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteTenantLogic {
	return &DeleteTenantLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type DeleteTenantReq struct {
	Id int64 `path:"id"`
}

type DeleteTenantResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (l *DeleteTenantLogic) DeleteTenant(req *DeleteTenantReq) (*DeleteTenantResp, error) {
	_, err := l.svcCtx.TenantModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == model.ErrNotFound {
			return &DeleteTenantResp{
				Code:    404,
				Message: "商户不存在",
			}, nil
		}
		l.Error("查询商户失败:", err)
		return &DeleteTenantResp{
			Code:    500,
			Message: "删除商户失败，请稍后重试",
		}, nil
	}

	err = l.svcCtx.TenantModel.Delete(l.ctx, req.Id)
	if err != nil {
		l.Error("删除商户失败:", err)
		return &DeleteTenantResp{
			Code:    500,
			Message: "删除商户失败，请稍后重试",
		}, nil
	}

	return &DeleteTenantResp{
		Code:    200,
		Message: "删除成功",
	}, nil
}
