// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package approval

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApprovalActionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// FR-WO-08 审批操作（通过/驳回/补料/退回，幂等）
func NewApprovalActionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApprovalActionLogic {
	return &ApprovalActionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ApprovalActionLogic) ApprovalAction(req *types.ApprovalActionReq) (resp *types.ApprovalActionResp, err error) {
	// todo: add your logic here and delete this line

	return
}
