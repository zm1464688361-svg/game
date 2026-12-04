// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package approval

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tuyou-support/internal/logic/approval"
	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"
)

// FR-WO-08 待审批列表（按层级过滤）
func ApprovalPendingHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ApprovalPendingReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := approval.NewApprovalPendingLogic(r.Context(), svcCtx)
		resp, err := l.ApprovalPending(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
