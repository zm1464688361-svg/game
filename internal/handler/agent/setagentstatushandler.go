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

// FR-AW-03 坐席状态切换
func SetAgentStatusHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AgentStatusReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := agent.NewSetAgentStatusLogic(r.Context(), svcCtx)
		resp, err := l.SetAgentStatus(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
