// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package upload

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PresignLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// FR-CH-05 附件预签名直传
func NewPresignLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PresignLogic {
	return &PresignLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PresignLogic) Presign(req *types.PresignReq) (resp *types.PresignResp, err error) {
	// todo: add your logic here and delete this line

	return
}
