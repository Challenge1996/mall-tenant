package handler

import (
	"net/http"

	"mall-tenant/backend/internal/logic"
	"mall-tenant/backend/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetAdminInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewGetAdminInfoLogic(r.Context(), svcCtx)
		resp, err := l.GetAdminInfo()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
