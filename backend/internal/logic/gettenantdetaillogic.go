package logic

import (
	"context"

	"mall-tenant/backend/internal/model"
	"mall-tenant/backend/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTenantDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetTenantDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTenantDetailLogic {
	return &GetTenantDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type GetTenantDetailReq struct {
	Id int64 `path:"id"`
}

type GetTenantDetailRespData struct {
	Id              int64  `json:"id"`
	TenantId        string `json:"tenantId"`
	ShopName        string `json:"shopName"`
	ShopStatus      int64  `json:"shopStatus"`
	ValidFrom       string `json:"validFrom"`
	ValidTo         string `json:"validTo"`
	ContactName     string `json:"contactName"`
	ContactPhone    string `json:"contactPhone"`
	ContactEmail    string `json:"contactEmail"`
	ShopAddress     string `json:"shopAddress"`
	BusinessLicense string `json:"businessLicense"`
	ShopLogo        string `json:"shopLogo"`
	Description     string `json:"description"`
	CreatedAt       string `json:"createdAt"`
	UpdatedAt       string `json:"updatedAt"`
}

type GetTenantDetailResp struct {
	Code    int                    `json:"code"`
	Message string                 `json:"message"`
	Data    *GetTenantDetailRespData `json:"data"`
}

func (l *GetTenantDetailLogic) GetTenantDetail(req *GetTenantDetailReq) (*GetTenantDetailResp, error) {
	tenant, err := l.svcCtx.TenantModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == model.ErrNotFound {
			return &GetTenantDetailResp{
				Code:    404,
				Message: "商户不存在",
			}, nil
		}
		l.Error("查询商户详情失败:", err)
		return &GetTenantDetailResp{
			Code:    500,
			Message: "查询商户详情失败，请稍后重试",
		}, nil
	}

	return &GetTenantDetailResp{
		Code:    200,
		Message: "查询成功",
		Data: &GetTenantDetailRespData{
			Id:              tenant.Id,
			TenantId:        tenant.TenantId,
			ShopName:        tenant.ShopName,
			ShopStatus:      tenant.ShopStatus,
			ValidFrom:       tenant.ValidFrom.Format("2006-01-02"),
			ValidTo:         tenant.ValidTo.Format("2006-01-02"),
			ContactName:     tenant.ContactName,
			ContactPhone:    tenant.ContactPhone,
			ContactEmail:    tenant.ContactEmail.String,
			ShopAddress:     tenant.ShopAddress.String,
			BusinessLicense: tenant.BusinessLicense.String,
			ShopLogo:        tenant.ShopLogo.String,
			Description:     tenant.Description.String,
			CreatedAt:       tenant.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:       tenant.UpdatedAt.Format("2006-01-02 15:04:05"),
		},
	}, nil
}
