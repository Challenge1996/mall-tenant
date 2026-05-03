package logic

import (
	"context"
	"time"

	"mall-tenant/backend/internal/svc"
	"mall-tenant/backend/internal/utils"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type LoginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRespData struct {
	Token     string `json:"token"`
	ExpiresIn int64  `json:"expiresIn"`
}

type LoginResp struct {
	Code    int            `json:"code"`
	Message string         `json:"message"`
	Data    *LoginRespData `json:"data"`
}

func (l *LoginLogic) Login(req *LoginReq) (*LoginResp, error) {
	admin, err := l.svcCtx.AdminModel.FindOneByUsername(l.ctx, req.Username)
	if err != nil {
		return &LoginResp{
			Code:    400,
			Message: "用户名或密码错误",
		}, nil
	}

	if admin.Status != 1 {
		return &LoginResp{
			Code:    403,
			Message: "账户已被禁用",
		}, nil
	}

	if !utils.CheckPassword(req.Password, admin.Password) {
		return &LoginResp{
			Code:    400,
			Message: "用户名或密码错误",
		}, nil
	}

	var roleId *int64
	if admin.RoleId.Valid {
		roleId = &admin.RoleId.Int64
	}

	token, err := utils.GeneratePlatformToken(
		admin.Id,
		roleId,
		l.svcCtx.Config.Auth.AccessSecret,
		l.svcCtx.Config.Auth.AccessExpire,
	)
	if err != nil {
		l.Error("生成Token失败:", err)
		return &LoginResp{
			Code:    500,
			Message: "登录失败，请稍后重试",
		}, nil
	}

	err = l.svcCtx.AdminModel.UpdateLoginInfo(l.ctx, admin.Id, time.Now(), getClientIP(l.ctx))
	if err != nil {
		l.Error("更新登录信息失败:", err)
	}

	return &LoginResp{
		Code:    200,
		Message: "登录成功",
		Data: &LoginRespData{
			Token:     token.Token,
			ExpiresIn: token.ExpiresIn,
		},
	}, nil
}

func getClientIP(ctx context.Context) string {
	return "127.0.0.1"
}
