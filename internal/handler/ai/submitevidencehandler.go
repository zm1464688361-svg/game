// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package ai

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tuyou-support/internal/logic/ai"
	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"
)

// C6 证据提交/确认（校验前置）
func SubmitEvidenceHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.EvidenceSubmitReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := ai.NewSubmitEvidenceLogic(r.Context(), svcCtx)
		resp, err := l.SubmitEvidence(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
