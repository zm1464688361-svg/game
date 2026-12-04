// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package ticket

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConfirmTicketLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// FR-WO-09 玩家确认关闭
func NewConfirmTicketLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConfirmTicketLogic {
	return &ConfirmTicketLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ConfirmTicketLogic) ConfirmTicket(req *types.ConfirmReq) (resp *types.TicketDetailResp, err error) {
	// todo: add your logic here and delete this line

	return
}
