package handler

import (
	"net/http"

	"mall-tenant/backend/internal/logic"
	"mall-tenant/backend/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func UpdateAdminInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req logic.UpdateAdminInfoReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewUpdateAdminInfoLogic(r.Context(), svcCtx)
		resp, err := l.UpdateAdminInfo(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
