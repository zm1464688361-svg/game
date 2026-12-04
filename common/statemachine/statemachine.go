// Package statemachine 工单状态机（FR-WO-04）。
// 设计要点：
//  1. 迁移规则配置化（Transitions 表驱动），新增迁移不改代码；
//  2. 所有变更走统一入口，禁止业务模块直接 UPDATE 工单表；
//  3. 迁移 = 条件更新 + 版本号 + 审计，三者同事务；
//  4. 并发冲突（条件更新影响 0 行）返回 ErrConflict，调用方提示刷新。
package statemachine

import (
	"context"
	"errors"
)

// Txer 事务执行器接口：兼容 go-zero sqlx.Session（ExecCtx）。
type Txer interface {
	ExecCtx(ctx context.Context, query string, args ...interface{}) (sqlResult, error)
}

type sqlResult interface {
	RowsAffected() (int64, error)
}

// 状态常量（FR-WO-04 状态机）
const (
	Created       = "CREATED"
	Queued        = "QUEUED"
	Assigned      = "ASSIGNED"
	Processing    = "PROCESSING"
	PendingPlayer = "PENDING_PLAYER"
	Escalated     = "ESCALATED"
	Resolved      = "RESOLVED"
	Closed        = "CLOSED"
	Cancelled     = "CANCELLED"
)

var ErrConflict = errors.New("statemachine: status changed concurrently, refresh and retry")
var ErrIllegalTransition = errors.New("statemachine: illegal transition")

// defaultTransitions 合法迁移表（对应《项目深度分析》6.2 节）。
// 生产环境可改为从配置中心加载，加载后覆盖此默认值。
var defaultTransitions = map[string][]string{
	Created:       {Queued, Cancelled},
	Queued:        {Assigned, Cancelled},
	Assigned:      {Processing, Queued}, // QUEUED 为派单超时释放
	Processing:    {PendingPlayer, Escalated, Resolved},
	PendingPlayer: {Processing, Cancelled},
	Escalated:     {Processing},
	Resolved:      {Closed, Queued}, // Queued 为重开
	Closed:        {Queued},         // 关单后 30 天内重开
}

// Machine 可配置状态机。
type Machine struct {
	transitions map[string][]string
}

func New() *Machine { return &Machine{transitions: defaultTransitions} }

// Load 覆盖默认迁移表（配置中心下发）。
func (m *Machine) Load(transitions map[string][]string) { m.transitions = transitions }

// Legal 判断迁移是否合法。
func (m *Machine) Legal(from, to string) bool {
	for _, t := range m.transitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

// AllowedActions 返回当前状态允许的目标状态（驱动前端按钮显隐）。
func (m *Machine) AllowedActions(from string) []string {
	return m.transitions[from]
}

// TransitionInput 一次迁移的入参。
type TransitionInput struct {
	TicketID        string
	FromStatus      string
	ToStatus        string
	ExpectedVersion int64
	Operator        string
	Reason          string
	Channel         string
}

// Transition 执行迁移：条件更新 + 版本号 + 审计写入，同一事务。
//
// 对应 SQL（与《项目深度分析》6.3 一致）：
//
//	UPDATE ticket SET status=?, version=version+1, updated_by=?
//	WHERE id=? AND status=? AND version=?;
//	INSERT INTO audit_log (...) VALUES (...);
func Transition(ctx context.Context, tx Txer, in TransitionInput, m *Machine) error {
	if !m.Legal(in.FromStatus, in.ToStatus) {
		return ErrIllegalTransition
	}

	res, err := tx.ExecCtx(ctx,
		`UPDATE ticket SET status = ?, version = version + 1, updated_by = ?
		 WHERE id = ? AND status = ? AND version = ?`,
		in.ToStatus, in.Operator, in.TicketID, in.FromStatus, in.ExpectedVersion,
	)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrConflict // 并发冲突或状态已变，拒绝覆盖
	}

	_, err = tx.ExecCtx(ctx,
		`INSERT INTO audit_log (operator, action, object, before_val, after_val, channel)
		 VALUES (?, 'ticket_transition', ?, ?, ?, ?)`,
		in.Operator, in.TicketID, in.FromStatus, in.ToStatus, in.Channel,
	)
	return err
}
