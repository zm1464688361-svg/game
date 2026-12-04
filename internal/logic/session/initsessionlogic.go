// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package session

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type InitSessionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// C1 会话初始化（幂等：账号+渠道+活跃窗口）
func NewInitSessionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InitSessionLogic {
	return &InitSessionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *InitSessionLogic) InitSession(req *types.InitSessionReq) (resp *types.InitSessionResp, err error) {
	// todo: add your logic here and delete this line

	return
}
