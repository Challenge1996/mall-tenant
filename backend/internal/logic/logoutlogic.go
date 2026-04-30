package logic

import (
	"context"

	"mall-tenant/backend/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type LogoutLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type LogoutResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (l *LogoutLogic) Logout() (*LogoutResp, error) {
	userId := l.ctx.Value("userId")
	if userId != nil {
		l.Info("管理员退出登录, userId:", userId)
	}

	return &LogoutResp{
		Code:    200,
		Message: "退出成功",
	}, nil
}
