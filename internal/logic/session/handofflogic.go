// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package session

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type HandoffLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// C7 转人工（只能进一线队列）
func NewHandoffLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HandoffLogic {
	return &HandoffLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HandoffLogic) Handoff(req *types.HandoffReq) (resp *types.HandoffResp, err error) {
	// todo: add your logic here and delete this line

	return
}
