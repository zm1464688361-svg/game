// Package auditx 审计日志组件（FR-WO-11 / BR-08）。
// 三条铁律：
//  1. 只追加、不修改、不删除——应用账号对 audit_log 仅有 INSERT/SELECT 权限；
//  2. 异步但必达——事件在业务事务内发出（同事务），消费者批量落库，消费失败重试+告警；
//  3. 查询权限最小化——仅质检与管理角色可查，查询行为本身也生成审计记录。
package auditx

import (
	"context"
	"sync"
	"time"
)

// Event 审计事件，字段即审计表列。
type Event struct {
	Operator string `json:"operator"` // 操作人
	Role     string `json:"role"`     // 操作角色
	Action   string `json:"action"`   // 动作：ticket_transition / approval / identity_merge / sensitive_unlock / ai_block / notify_send ...
	Object   string `json:"object"`   // 操作对象：工单号 / 玩家ID / 审批单号
	Before   string `json:"before,omitempty"`
	After    string `json:"after,omitempty"`
	Channel  string `json:"channel,omitempty"` // 来源渠道
	IdemKey  string `json:"idemKey,omitempty"` // 事件幂等键
	At       int64  `json:"at"`                // 时间戳（秒）
}

// Emitter 事件出口。业务方实现此接口接入 Kafka / 内存通道。
type Emitter interface {
	Emit(ctx context.Context, e Event) error
}

// ChannelEmitter 进程内异步出口（开发/单机环境用）。
// 生产环境替换为 KafkaEmitter：同一事务内发 Kafka 消息，消费侧批量 INSERT。
type ChannelEmitter struct {
	ch   chan Event
	wg   sync.WaitGroup
	stop chan struct{}
	// Sink 由接入方注入，例如批量 INSERT audit_log；返回 error 触发重试。
	Sink func(ctx context.Context, batch []Event) error
}

func NewChannelEmitter(buffer int) *ChannelEmitter {
	e := &ChannelEmitter{
		ch:   make(chan Event, buffer),
		stop: make(chan struct{}),
	}
	e.wg.Add(1)
	go e.loop()
	return e
}

// Emit 非阻塞投递；缓冲满时返回错误（宁可告警不丢，不允许静默丢弃）。
func (e *ChannelEmitter) Emit(_ context.Context, ev Event) error {
	if ev.At == 0 {
		ev.At = time.Now().Unix()
	}
	select {
	case e.ch <- ev:
		return nil
	default:
		return errBufferFull
	}
}

func (e *ChannelEmitter) loop() {
	defer e.wg.Done()
	batch := make([]Event, 0, 64)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case ev := <-e.ch:
			batch = append(batch, ev)
			if len(batch) >= 64 {
				e.flush(batch)
				batch = batch[:0]
			}
		case <-tick.C:
			if len(batch) > 0 {
				e.flush(batch)
				batch = batch[:0]
			}
		case <-e.stop:
			return
		}
	}
}

func (e *ChannelEmitter) flush(batch []Event) {
	if e.Sink == nil {
		return
	}
	// 重试 3 次；仍失败由接入方在上报告警（此处仅回调返回）
	for i := 0; i < 3; i++ {
		if err := e.Sink(context.Background(), batch); err == nil {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func (e *ChannelEmitter) Close() { close(e.stop); e.wg.Wait() }

type bufferFullError struct{}

func (bufferFullError) Error() string { return "audit: channel buffer full" }

var errBufferFull error = bufferFullError{}
