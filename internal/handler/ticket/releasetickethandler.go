// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package ticket

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tuyou-support/internal/logic/ticket"
	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"
)

// FR-WO-07 释放回队
func ReleaseTicketHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ReleaseTicketReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := ticket.NewReleaseTicketLogic(r.Context(), svcCtx)
		resp, err := l.ReleaseTicket(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
