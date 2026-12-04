// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package ticket

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"
)

type TicketDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// FR-WO-04 工单详情（含状态机允许动作）。
// allowedActions 由状态机配置驱动（非前端写死），状态机改配置后前端不发版。
func NewTicketDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TicketDetailLogic {
	return &TicketDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TicketDetailLogic) TicketDetail(req *types.TicketIdReq) (*types.TicketDetailResp, error) {
	var row struct {
		Id       string
		PlayerId int64
		Type     string
		Status   string
		Version  int64
		Channel  string
		HighRisk int
	}
	err := l.svcCtx.DB.QueryRowCtx(l.ctx, &row,
		`SELECT id, player_id, type, status, version, channel, high_risk
		 FROM ticket WHERE id = ?`,
		req.TicketId)
	if err != nil {
		return nil, err
	}

	// TODO: 补充 fields、timeline（audit_log 关联查询）、approvalId 查询。
	resp := &types.TicketDetailResp{
		TicketId:       row.Id,
		Type:           row.Type,
		Status:         row.Status,
		Version:        row.Version,
		PlayerId:       row.PlayerId,
		HighRisk:       row.HighRisk == 1,
		AllowedActions: l.svcCtx.State.AllowedActions(row.Status),
	}
	_ = row.Channel
	return resp, nil
}
