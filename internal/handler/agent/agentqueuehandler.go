// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package agent

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tuyou-support/internal/logic/agent"
	"tuyou-support/internal/svc"
)

// FR-AW-01 混合队列视图
func AgentQueueHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := agent.NewAgentQueueLogic(r.Context(), svcCtx)
		resp, err := l.AgentQueue()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
