// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package upload

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tuyou-support/internal/logic/upload"
	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"
)

// FR-CH-05 附件预签名直传
func PresignHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PresignReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := upload.NewPresignLogic(r.Context(), svcCtx)
		resp, err := l.Presign(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
