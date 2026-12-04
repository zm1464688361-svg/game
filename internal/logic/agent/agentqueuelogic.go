// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package agent

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AgentQueueLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// FR-AW-01 混合队列视图
func NewAgentQueueLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AgentQueueLogic {
	return &AgentQueueLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AgentQueueLogic) AgentQueue() (resp *types.AgentQueueResp, err error) {
	// todo: add your logic here and delete this line

	return
}
