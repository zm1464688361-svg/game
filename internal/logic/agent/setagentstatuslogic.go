// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package agent

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetAgentStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// FR-AW-03 坐席状态切换
func NewSetAgentStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetAgentStatusLogic {
	return &SetAgentStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SetAgentStatusLogic) SetAgentStatus(req *types.AgentStatusReq) (resp *types.TicketListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
