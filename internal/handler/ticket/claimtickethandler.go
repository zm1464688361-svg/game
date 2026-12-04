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

// FR-WO-07 抢单（条件更新，仅一人成功）
func ClaimTicketHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ClaimTicketReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := ticket.NewClaimTicketLogic(r.Context(), svcCtx)
		resp, err := l.ClaimTicket(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
