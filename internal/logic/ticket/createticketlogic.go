// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package ticket

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"

	"tuyou-support/common/auditx"
	"tuyou-support/common/idempotent"
	"tuyou-support/internal/svc"
	"tuyou-support/internal/types"
)

type CreateTicketLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// C6/FR-WO-01 创建工单（幂等键：渠道+玩家+类型+时间窗）
// 流程（FR-WO-01）：查幂等表命中 → 直接返回原工单；未命中 → 同一事务内
// 登记幂等键 + 创建工单（CREATED）+ 发审计事件。路由（CREATED→QUEUED）由
// 工单创建事件的消费者异步执行（见 B19 路由分派）。
func NewCreateTicketLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTicketLogic {
	return &CreateTicketLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateTicketLogic) CreateTicket(req *types.CreateTicketReq) (*types.CreateTicketResp, error) {
	key := req.IdempotentKey
	if key == "" {
		// 未携带幂等键时按规则生成：渠道+玩家+类型+时间窗
		key = fmt.Sprintf("%s_%d_%s_%s", req.Channel, req.PlayerId, req.Type,
			time.Now().Format("2006010215"))
	}

	// 1. 快速路径：幂等键命中则返回原工单
	if bizID, qerr := idempotent.QueryBizID(l.ctx, l.svcCtx.DB, "ticket_create", key); qerr == nil {
		return &types.CreateTicketResp{TicketId: bizID, Duplicated: true, Status: "QUEUED"}, nil
	}

	ticketID := newTicketID()
	duplicated := false

	// 2. 事务内：登记幂等键 + 创建工单 + 发审计事件
	err := l.svcCtx.DB.TransactCtx(l.ctx, func(txCtx context.Context, session sqlx.Session) error {
		res, ierr := idempotent.Register(txCtx, session, "ticket_create", key, ticketID)
		if ierr != nil {
			return ierr
		}
		if res.Duplicated {
			// 并发插入冲突：唯一索引兜底，事务提交后回查原工单号返回
			duplicated = true
			return nil
		}

		if _, ierr = session.ExecCtx(txCtx,
			`INSERT INTO ticket (id, player_id, type, channel, status, version, session_id, call_id, created_by)
			 VALUES (?, ?, ?, ?, 'CREATED', 1, ?, ?, ?)`,
			ticketID, req.PlayerId, req.Type, req.Channel,
			req.SessionId, req.CallId, fmt.Sprintf("player:%d", req.PlayerId)); ierr != nil {
			return ierr
		}

		return l.svcCtx.Audit.Emit(l.ctx, auditx.Event{
			Operator: fmt.Sprintf("player:%d", req.PlayerId),
			Role:     "player",
			Action:   "ticket_create",
			Object:   ticketID,
			After:    "CREATED",
			Channel:  req.Channel,
			IdemKey:  key,
		})
	})
	if err != nil {
		return nil, err
	}

	if duplicated {
		bizID, qerr := idempotent.QueryBizID(l.ctx, l.svcCtx.DB, "ticket_create", key)
		if qerr != nil {
			return nil, qerr
		}
		return &types.CreateTicketResp{TicketId: bizID, Duplicated: true, Status: "QUEUED"}, nil
	}

	// TODO: 发布工单创建事件（Kafka topic=config.Kafka.TicketEventTopic），
	// 路由服务消费后执行 CREATED -> QUEUED 并计算优先级入队。
	return &types.CreateTicketResp{TicketId: ticketID, Status: "CREATED"}, nil
}

// newTicketID 生成工单号：TK + 时间戳 + 随机段。
func newTicketID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("TK%s%s", time.Now().Format("20060102150405"), hex.EncodeToString(b)[:8])
}
