package logic

import (
	"context"

	"mall-tenant/backend/internal/model"
	"mall-tenant/backend/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateTenantStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateTenantStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateTenantStatusLogic {
	return &UpdateTenantStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type UpdateTenantStatusReq struct {
	Id         int64 `json:"id"`
	ShopStatus int64 `json:"shopStatus"`
}

type UpdateTenantStatusResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (l *UpdateTenantStatusLogic) UpdateTenantStatus(req *UpdateTenantStatusReq) (*UpdateTenantStatusResp, error) {
	if req.ShopStatus != 0 && req.ShopStatus != 1 {
		return &UpdateTenantStatusResp{
			Code:    400,
			Message: "状态值无效，只能是0或1",
		}, nil
	}

	_, err := l.svcCtx.TenantModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == model.ErrNotFound {
			return &UpdateTenantStatusResp{
				Code:    404,
				Message: "商户不存在",
			}, nil
		}
		l.Error("查询商户失败:", err)
		return &UpdateTenantStatusResp{
			Code:    500,
			Message: "更新商户状态失败，请稍后重试",
		}, nil
	}

	err = l.svcCtx.TenantModel.UpdateShopStatus(l.ctx, req.Id, req.ShopStatus)
	if err != nil {
		l.Error("更新商户状态失败:", err)
		return &UpdateTenantStatusResp{
			Code:    500,
			Message: "更新商户状态失败，请稍后重试",
		}, nil
	}

	var message string
	if req.ShopStatus == 1 {
		message = "商户已启用"
	} else {
		message = "商户已禁用"
	}

	return &UpdateTenantStatusResp{
		Code:    200,
		Message: message,
	}, nil
}
