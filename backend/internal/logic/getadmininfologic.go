package logic

import (
	"context"
	"database/sql"

	"mall-tenant/backend/internal/model"
	"mall-tenant/backend/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetAdminInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAdminInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAdminInfoLogic {
	return &GetAdminInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type AdminInfoRespData struct {
	Id       int64  `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
}

type AdminInfoResp struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Data    *AdminInfoRespData `json:"data"`
}

func (l *GetAdminInfoLogic) GetAdminInfo() (*AdminInfoResp, error) {
	userId := l.ctx.Value("userId")
	if userId == nil {
		return &AdminInfoResp{
			Code:    401,
			Message: "未授权访问",
		}, nil
	}

	adminId := userId.(int64)
	admin, err := l.svcCtx.AdminModel.FindOne(l.ctx, adminId)
	if err != nil {
		if err == model.ErrNotFound {
			return &AdminInfoResp{
				Code:    404,
				Message: "管理员不存在",
			}, nil
		}
		l.Error("查询管理员信息失败:", err)
		return &AdminInfoResp{
			Code:    500,
			Message: "获取信息失败",
		}, nil
	}

	return &AdminInfoResp{
		Code:    200,
		Message: "获取成功",
		Data: &AdminInfoRespData{
			Id:       admin.Id,
			Username: admin.Username,
			Nickname: nullStringToString(admin.Nickname),
			Avatar:   nullStringToString(admin.Avatar),
			Phone:    nullStringToString(admin.Phone),
			Email:    nullStringToString(admin.Email),
		},
	}, nil
}

func nullStringToString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}
