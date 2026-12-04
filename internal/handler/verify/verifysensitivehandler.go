// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package verify

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tuyou-support/internal/logic/verify"
	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"
)

// FR-ID-03 高敏信息二次核验（失败3次锁定30分钟）
func VerifySensitiveHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.VerifyReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := verify.NewVerifySensitiveLogic(r.Context(), svcCtx)
		resp, err := l.VerifySensitive(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
