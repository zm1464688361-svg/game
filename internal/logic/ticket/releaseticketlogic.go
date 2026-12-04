// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package ticket

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReleaseTicketLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// FR-WO-07 释放回队
func NewReleaseTicketLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReleaseTicketLogic {
	return &ReleaseTicketLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ReleaseTicketLogic) ReleaseTicket(req *types.ReleaseTicketReq) (resp *types.ReleaseTicketResp, err error) {
	// todo: add your logic here and delete this line

	return
}
