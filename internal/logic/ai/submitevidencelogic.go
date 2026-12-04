// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package ai

import (
	"context"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SubmitEvidenceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// C6 证据提交/确认（校验前置）
func NewSubmitEvidenceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SubmitEvidenceLogic {
	return &SubmitEvidenceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SubmitEvidenceLogic) SubmitEvidence(req *types.EvidenceSubmitReq) (resp *types.EvidenceSubmitResp, err error) {
	// todo: add your logic here and delete this line

	return
}
