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

// FR-WO-08 审批操作（通过/驳回/补料/退回，幂等）
func ApprovalActionHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ApprovalActionReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := approval.NewApprovalActionLogic(r.Context(), svcCtx)
		resp, err := l.ApprovalAction(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
