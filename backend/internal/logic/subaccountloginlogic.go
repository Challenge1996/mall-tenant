package logic

import (
	"context"
	"time"

	"mall-tenant/backend/internal/model"
	"mall-tenant/backend/internal/svc"
	"mall-tenant/backend/internal/utils"

	"github.com/zeromicro/go-zero/core/logx"
)

type SubAccountLoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSubAccountLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SubAccountLoginLogic {
	return &SubAccountLoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type SubAccountLoginReq struct {
	TenantId string `json:"tenantId"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type SubAccountLoginRespData struct {
	Token     string `json:"token"`
	ExpiresIn int64  `json:"expiresIn"`
}

type SubAccountLoginResp struct {
	Code    int                      `json:"code"`
	Message string                   `json:"message"`
	Data    *SubAccountLoginRespData `json:"data"`
}

func (l *SubAccountLoginLogic) SubAccountLogin(req *SubAccountLoginReq) (*SubAccountLoginResp, error) {
	subAccount, err := l.svcCtx.SubAccountModel.FindOneByUsername(l.ctx, req.TenantId, req.Username)
	if err != nil {
		if err == model.ErrNotFound {
			return &SubAccountLoginResp{
				Code:    400,
				Message: "用户名或密码错误",
			}, nil
		}
		l.Error("查询子账号失败:", err)
		return &SubAccountLoginResp{
			Code:    500,
			Message: "登录失败，请稍后重试",
		}, nil
	}

	if subAccount.Status != 1 {
		return &SubAccountLoginResp{
			Code:    403,
			Message: "账户已被禁用",
		}, nil
	}

	if !utils.CheckPassword(req.Password, subAccount.Password) {
		return &SubAccountLoginResp{
			Code:    400,
			Message: "用户名或密码错误",
		}, nil
	}

	var roleId *int64
	if subAccount.RoleId.Valid {
		roleId = &subAccount.RoleId.Int64
	}

	token, err := utils.GenerateSubAccountToken(
		subAccount.Id,
		subAccount.TenantId,
		roleId,
		l.svcCtx.Config.Auth.AccessSecret,
		l.svcCtx.Config.Auth.AccessExpire,
	)
	if err != nil {
		l.Error("生成Token失败:", err)
		return &SubAccountLoginResp{
			Code:    500,
			Message: "登录失败，请稍后重试",
		}, nil
	}

	err = l.svcCtx.SubAccountModel.UpdateLoginInfo(l.ctx, subAccount.Id, time.Now(), getClientIP(l.ctx))
	if err != nil {
		l.Error("更新登录信息失败:", err)
	}

	return &SubAccountLoginResp{
		Code:    200,
		Message: "登录成功",
		Data: &SubAccountLoginRespData{
			Token:     token.Token,
			ExpiresIn: token.ExpiresIn,
		},
	}, nil
}
