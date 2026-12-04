// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package agent

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetAgentCapacityLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// FR-AW-04 容量设置（并发上限/电话开关）
func NewSetAgentCapacityLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetAgentCapacityLogic {
	return &SetAgentCapacityLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SetAgentCapacityLogic) SetAgentCapacity(req *types.AgentCapacityReq) (resp *types.AgentQueueResp, err error) {
	// todo: add your logic here and delete this line

	return
}
