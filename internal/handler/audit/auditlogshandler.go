// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package audit

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tuyou-support/internal/logic/audit"
	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"
)

// FR-WO-11 审计日志查询（仅质检/管理角色）
func AuditLogsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AuditLogReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := audit.NewAuditLogsLogic(r.Context(), svcCtx)
		resp, err := l.AuditLogs(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
