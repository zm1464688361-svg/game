// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package session

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PullMessagesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// C2 增量拉取消息（断线补偿）
func NewPullMessagesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PullMessagesLogic {
	return &PullMessagesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PullMessagesLogic) PullMessages(req *types.PullMessageReq) (resp *types.PullMessageResp, err error) {
	// todo: add your logic here and delete this line

	return
}
