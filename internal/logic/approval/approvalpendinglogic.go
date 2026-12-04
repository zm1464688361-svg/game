// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package approval

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApprovalPendingLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// FR-WO-08 待审批列表（按层级过滤）
func NewApprovalPendingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApprovalPendingLogic {
	return &ApprovalPendingLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ApprovalPendingLogic) ApprovalPending(req *types.ApprovalPendingReq) (resp *types.ApprovalPendingResp, err error) {
	// todo: add your logic here and delete this line

	return
}
