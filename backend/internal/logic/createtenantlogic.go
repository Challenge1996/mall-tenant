package logic

import (
	"context"
	"database/sql"
	"time"

	"mall-tenant/backend/internal/model"
	"mall-tenant/backend/internal/svc"
	"mall-tenant/backend/internal/utils"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateTenantLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateTenantLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTenantLogic {
	return &CreateTenantLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type CreateTenantReq struct {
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

type CreateTenantRespData struct {
	TenantId string `json:"tenantId"`
}

type CreateTenantResp struct {
	Code    int                  `json:"code"`
	Message string               `json:"message"`
	Data    *CreateTenantRespData `json:"data"`
}

func (l *CreateTenantLogic) CreateTenant(req *CreateTenantReq) (*CreateTenantResp, error) {
	validFrom, err := time.Parse("2006-01-02", req.ValidFrom)
	if err != nil {
		return &CreateTenantResp{
			Code:    400,
			Message: "有效期开始日期格式错误",
		}, nil
	}

	validTo, err := time.Parse("2006-01-02", req.ValidTo)
	if err != nil {
		return &CreateTenantResp{
			Code:    400,
			Message: "有效期结束日期格式错误",
		}, nil
	}

	if validTo.Before(validFrom) {
		return &CreateTenantResp{
			Code:    400,
			Message: "有效期结束日期不能早于开始日期",
		}, nil
	}

	tenantId, err := utils.GenerateTenantId(l.ctx, l.svcCtx.TenantIdSequenceModel)
	if err != nil {
		l.Error("生成商户ID失败:", err)
		return &CreateTenantResp{
			Code:    500,
			Message: "创建商户失败，请稍后重试",
		}, nil
	}

	tenant := &model.Tenant{
		TenantId:       tenantId,
		ShopName:       req.ShopName,
		ShopStatus:     1,
		ValidFrom:      validFrom,
		ValidTo:        validTo,
		ContactName:    req.ContactName,
		ContactPhone:   req.ContactPhone,
		ContactEmail:   sql.NullString{String: req.ContactEmail, Valid: req.ContactEmail != ""},
		ShopAddress:    sql.NullString{String: req.ShopAddress, Valid: req.ShopAddress != ""},
		BusinessLicense: sql.NullString{String: req.BusinessLicense, Valid: req.BusinessLicense != ""},
		ShopLogo:       sql.NullString{String: req.ShopLogo, Valid: req.ShopLogo != ""},
		Description:    sql.NullString{String: req.Description, Valid: req.Description != ""},
		Status:         1,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	_, err = l.svcCtx.TenantModel.Insert(l.ctx, tenant)
	if err != nil {
		l.Error("创建商户失败:", err)
		return &CreateTenantResp{
			Code:    500,
			Message: "创建商户失败，请稍后重试",
		}, nil
	}

	return &CreateTenantResp{
		Code:    200,
		Message: "创建成功",
		Data: &CreateTenantRespData{
			TenantId: tenantId,
		},
	}, nil
}
