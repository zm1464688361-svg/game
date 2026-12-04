// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package verify

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type VerifySensitiveLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// FR-ID-03 高敏信息二次核验（失败3次锁定30分钟）
func NewVerifySensitiveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VerifySensitiveLogic {
	return &VerifySensitiveLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *VerifySensitiveLogic) VerifySensitive(req *types.VerifyReq) (resp *types.VerifyResp, err error) {
	// todo: add your logic here and delete this line

	return
}
