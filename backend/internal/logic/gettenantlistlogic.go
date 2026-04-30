package logic

import (
	"context"

	"mall-tenant/backend/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTenantListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetTenantListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTenantListLogic {
	return &GetTenantListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type GetTenantListReq struct {
	Page         int64  `form:"page,default=1"`
	PageSize     int64  `form:"pageSize,default=10"`
	ShopName     string `form:"shopName,optional"`
	ContactPhone string `form:"contactPhone,optional"`
	ShopStatus   *int64 `form:"shopStatus,optional"`
}

type TenantListItem struct {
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

type GetTenantListRespData struct {
	List     []*TenantListItem `json:"list"`
	Total    int64             `json:"total"`
	Page     int64             `json:"page"`
	PageSize int64             `json:"pageSize"`
}

type GetTenantListResp struct {
	Code    int                  `json:"code"`
	Message string               `json:"message"`
	Data    *GetTenantListRespData `json:"data"`
}

func (l *GetTenantListLogic) GetTenantList(req *GetTenantListReq) (*GetTenantListResp, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	tenants, total, err := l.svcCtx.TenantModel.FindList(l.ctx, req.Page, req.PageSize, req.ShopName, req.ContactPhone, req.ShopStatus)
	if err != nil {
		l.Error("查询商户列表失败:", err)
		return &GetTenantListResp{
			Code:    500,
			Message: "查询商户列表失败，请稍后重试",
		}, nil
	}

	list := make([]*TenantListItem, 0, len(tenants))
	for _, tenant := range tenants {
		item := &TenantListItem{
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
		}
		list = append(list, item)
	}

	return &GetTenantListResp{
		Code:    200,
		Message: "查询成功",
		Data: &GetTenantListRespData{
			List:     list,
			Total:    total,
			Page:     req.Page,
			PageSize: req.PageSize,
		},
	}, nil
}
