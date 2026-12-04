// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package agent

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tuyou-support/internal/logic/agent"
	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"
)

// FR-AW-04 容量设置（并发上限/电话开关）
func SetAgentCapacityHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AgentCapacityReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := agent.NewSetAgentCapacityLogic(r.Context(), svcCtx)
		resp, err := l.SetAgentCapacity(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
