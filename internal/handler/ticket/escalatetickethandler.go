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

// BR-02 升级（四要素齐备校验，只能向上一级）
func EscalateTicketHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.EscalateReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := ticket.NewEscalateTicketLogic(r.Context(), svcCtx)
		resp, err := l.EscalateTicket(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
