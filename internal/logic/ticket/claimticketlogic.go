// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package ticket

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"
)

type ClaimTicketLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// FR-WO-07 抢单（条件更新，仅一人成功）。
// 正确性完全依赖这条 SQL 的原子性，不加分布式锁、不做先查后改：
//
//	UPDATE ticket SET assignee=?, status='ASSIGNED', version=version+1
//	WHERE id=? AND status='QUEUED' AND assignee IS NULL;
//
// 影响行数 1 = 抢单成功；0 = 已被抢或状态已变。
func NewClaimTicketLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ClaimTicketLogic {
	return &ClaimTicketLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ClaimTicketLogic) ClaimTicket(req *types.ClaimTicketReq) (*types.ClaimTicketResp, error) {
	agentID := agentIDFromCtx(l.ctx)

	res, err := l.svcCtx.DB.ExecCtx(l.ctx,
		`UPDATE ticket SET assignee = ?, status = 'ASSIGNED', version = version + 1, updated_by = ?
		 WHERE id = ? AND status = 'QUEUED' AND assignee IS NULL`,
		agentID, agentID, req.TicketId)
	if err != nil {
		return nil, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}

	if err := l.svcCtx.Audit.Emit(l.ctx, auditEvent(agentID, "ticket_claim", req.TicketId,
		fmt.Sprintf("affected=%d", affected))); err != nil {
		l.Errorf("audit emit failed: %v", err) // 审计失败不阻塞主流程，告警由 emitter 层处理
	}

	if affected == 0 {
		return &types.ClaimTicketResp{Success: false, Msg: "手慢了，该工单已被其他坐席接单"}, nil
	}

	// TODO: 发布 ASSIGNED 事件（Kafka），驱动队列推送与 SLA 检查点更新。
	return &types.ClaimTicketResp{Success: true}, nil
}
