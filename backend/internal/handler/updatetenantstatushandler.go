package handler

import (
	"net/http"

	"mall-tenant/backend/internal/logic"
	"mall-tenant/backend/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func UpdateTenantStatusHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req logic.UpdateTenantStatusReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewUpdateTenantStatusLogic(r.Context(), svcCtx)
		resp, err := l.UpdateTenantStatus(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
