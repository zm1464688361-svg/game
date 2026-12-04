// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package ticket

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type EscalateTicketLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// BR-02 升级（四要素齐备校验，只能向上一级）
func NewEscalateTicketLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EscalateTicketLogic {
	return &EscalateTicketLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EscalateTicketLogic) EscalateTicket(req *types.EscalateReq) (resp *types.TicketDetailResp, err error) {
	// todo: add your logic here and delete this line

	return
}
