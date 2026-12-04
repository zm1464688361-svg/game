// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package ticket

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReopenTicketLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// FR-WO-09 玩家重开（窗口+次数校验，超3次转主管）
func NewReopenTicketLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReopenTicketLogic {
	return &ReopenTicketLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ReopenTicketLogic) ReopenTicket(req *types.ReopenReq) (resp *types.ReopenResp, err error) {
	// todo: add your logic here and delete this line

	return
}
