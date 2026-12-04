// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package ticket

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TicketListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// FR-WO-04/07 工单列表（坐席队列视图）
func NewTicketListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TicketListLogic {
	return &TicketListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TicketListLogic) TicketList(req *types.TicketListReq) (resp *types.TicketListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
