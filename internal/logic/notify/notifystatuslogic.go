// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package notify

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type NotifyStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// FR-NT-04 通知状态查询（独立于工单状态）
func NewNotifyStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *NotifyStatusLogic {
	return &NotifyStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *NotifyStatusLogic) NotifyStatus(req *types.NotifyStatusReq) (resp *types.NotifyStatusResp, err error) {
	// todo: add your logic here and delete this line

	return
}
