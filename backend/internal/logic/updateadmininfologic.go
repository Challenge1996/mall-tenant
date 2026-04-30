package logic

import (
	"context"
	"database/sql"

	"mall-tenant/backend/internal/model"
	"mall-tenant/backend/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateAdminInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateAdminInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateAdminInfoLogic {
	return &UpdateAdminInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type UpdateAdminInfoReq struct {
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
}

type UpdateAdminInfoResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (l *UpdateAdminInfoLogic) UpdateAdminInfo(req *UpdateAdminInfoReq) (*UpdateAdminInfoResp, error) {
	userId := l.ctx.Value("userId")
	if userId == nil {
		return &UpdateAdminInfoResp{
			Code:    401,
			Message: "未授权访问",
		}, nil
	}

	adminId := userId.(int64)
	admin, err := l.svcCtx.AdminModel.FindOne(l.ctx, adminId)
	if err != nil {
		if err == model.ErrNotFound {
			return &UpdateAdminInfoResp{
				Code:    404,
				Message: "管理员不存在",
			}, nil
		}
		l.Error("查询管理员信息失败:", err)
		return &UpdateAdminInfoResp{
			Code:    500,
			Message: "更新失败",
		}, nil
	}

	if req.Nickname != "" {
		admin.Nickname = sql.NullString{String: req.Nickname, Valid: true}
	}
	if req.Avatar != "" {
		admin.Avatar = sql.NullString{String: req.Avatar, Valid: true}
	}
	if req.Phone != "" {
		admin.Phone = sql.NullString{String: req.Phone, Valid: true}
	}
	if req.Email != "" {
		admin.Email = sql.NullString{String: req.Email, Valid: true}
	}

	err = l.svcCtx.AdminModel.Update(l.ctx, admin)
	if err != nil {
		l.Error("更新管理员信息失败:", err)
		return &UpdateAdminInfoResp{
			Code:    500,
			Message: "更新失败",
		}, nil
	}

	return &UpdateAdminInfoResp{
		Code:    200,
		Message: "更新成功",
	}, nil
}
