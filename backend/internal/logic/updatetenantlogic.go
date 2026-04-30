package logic

import (
	"context"
	"database/sql"
	"time"

	"mall-tenant/backend/internal/model"
	"mall-tenant/backend/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateTenantLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateTenantLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateTenantLogic {
	return &UpdateTenantLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type UpdateTenantReq struct {
	Id              int64  `json:"id"`
	ShopName        string `json:"shopName"`
	ValidFrom       string `json:"validFrom"`
	ValidTo         string `json:"validTo"`
	ContactName     string `json:"contactName"`
	ContactPhone    string `json:"contactPhone"`
	ContactEmail    string `json:"contactEmail"`
	ShopAddress     string `json:"shopAddress"`
	BusinessLicense string `json:"businessLicense"`
	ShopLogo        string `json:"shopLogo"`
	Description     string `json:"description"`
}

type UpdateTenantResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (l *UpdateTenantLogic) UpdateTenant(req *UpdateTenantReq) (*UpdateTenantResp, error) {
	tenant, err := l.svcCtx.TenantModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == model.ErrNotFound {
			return &UpdateTenantResp{
				Code:    404,
				Message: "商户不存在",
			}, nil
		}
		l.Error("查询商户失败:", err)
		return &UpdateTenantResp{
			Code:    500,
			Message: "更新商户失败，请稍后重试",
		}, nil
	}

	if req.ShopName != "" {
		tenant.ShopName = req.ShopName
	}

	if req.ValidFrom != "" {
		validFrom, err := time.Parse("2006-01-02", req.ValidFrom)
		if err != nil {
			return &UpdateTenantResp{
				Code:    400,
				Message: "有效期开始日期格式错误",
			}, nil
		}
		tenant.ValidFrom = validFrom
	}

	if req.ValidTo != "" {
		validTo, err := time.Parse("2006-01-02", req.ValidTo)
		if err != nil {
			return &UpdateTenantResp{
				Code:    400,
				Message: "有效期结束日期格式错误",
			}, nil
		}
		if validTo.Before(tenant.ValidFrom) {
			return &UpdateTenantResp{
				Code:    400,
				Message: "有效期结束日期不能早于开始日期",
			}, nil
		}
		tenant.ValidTo = validTo
	}

	if req.ContactName != "" {
		tenant.ContactName = req.ContactName
	}

	if req.ContactPhone != "" {
		tenant.ContactPhone = req.ContactPhone
	}

	if req.ContactEmail != "" {
		tenant.ContactEmail = sql.NullString{String: req.ContactEmail, Valid: true}
	}

	if req.ShopAddress != "" {
		tenant.ShopAddress = sql.NullString{String: req.ShopAddress, Valid: true}
	}

	if req.BusinessLicense != "" {
		tenant.BusinessLicense = sql.NullString{String: req.BusinessLicense, Valid: true}
	}

	if req.ShopLogo != "" {
		tenant.ShopLogo = sql.NullString{String: req.ShopLogo, Valid: true}
	}

	if req.Description != "" {
		tenant.Description = sql.NullString{String: req.Description, Valid: true}
	}

	err = l.svcCtx.TenantModel.Update(l.ctx, tenant)
	if err != nil {
		l.Error("更新商户失败:", err)
		return &UpdateTenantResp{
			Code:    500,
			Message: "更新商户失败，请稍后重试",
		}, nil
	}

	return &UpdateTenantResp{
		Code:    200,
		Message: "更新成功",
	}, nil
}
