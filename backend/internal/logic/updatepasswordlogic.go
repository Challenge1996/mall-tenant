package logic

import (
	"context"

	"mall-tenant/backend/internal/model"
	"mall-tenant/backend/internal/svc"
	"mall-tenant/backend/internal/utils"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdatePasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdatePasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePasswordLogic {
	return &UpdatePasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type UpdatePasswordReq struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

type UpdatePasswordResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (l *UpdatePasswordLogic) UpdatePassword(req *UpdatePasswordReq) (*UpdatePasswordResp, error) {
	userId := l.ctx.Value("userId")
	if userId == nil {
		return &UpdatePasswordResp{
			Code:    401,
			Message: "未授权访问",
		}, nil
	}

	adminId := userId.(int64)
	admin, err := l.svcCtx.AdminModel.FindOne(l.ctx, adminId)
	if err != nil {
		if err == model.ErrNotFound {
			return &UpdatePasswordResp{
				Code:    404,
				Message: "管理员不存在",
			}, nil
		}
		l.Error("查询管理员信息失败:", err)
		return &UpdatePasswordResp{
			Code:    500,
			Message: "密码修改失败",
		}, nil
	}

	if !utils.CheckPassword(req.OldPassword, admin.Password) {
		return &UpdatePasswordResp{
			Code:    400,
			Message: "原密码错误",
		}, nil
	}

	if len(req.NewPassword) < 6 {
		return &UpdatePasswordResp{
			Code:    400,
			Message: "新密码长度不能少于6位",
		}, nil
	}

	newPasswordHash, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		l.Error("密码加密失败:", err)
		return &UpdatePasswordResp{
			Code:    500,
			Message: "密码修改失败",
		}, nil
	}

	admin.Password = newPasswordHash
	err = l.svcCtx.AdminModel.Update(l.ctx, admin)
	if err != nil {
		l.Error("更新密码失败:", err)
		return &UpdatePasswordResp{
			Code:    500,
			Message: "密码修改失败",
		}, nil
	}

	return &UpdatePasswordResp{
		Code:    200,
		Message: "密码修改成功",
	}, nil
}
