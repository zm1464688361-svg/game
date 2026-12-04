// Package idempotent 提供基于 MySQL 唯一索引的幂等控制。
// 设计依据：BR-05 "至少一次投递 + 幂等消费"，创建/认领/解决/关闭/重开/通知必须有幂等键。
//
// 建表语句（在工单库执行）：
//
//	CREATE TABLE idempotent_key (
//	    biz_type  VARCHAR(32)  NOT NULL COMMENT '业务类型: ticket_create|notify_send|approval|session_init',
//	    idem_key  VARCHAR(128) NOT NULL COMMENT '幂等键',
//	    biz_id    VARCHAR(64)  NOT NULL COMMENT '首次执行生成的业务ID',
//	    created_at DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,
//	    PRIMARY KEY (biz_type, idem_key)
//	) ENGINE=InnoDB COMMENT='幂等键登记表';
package idempotent

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// ErrDuplicated 表示幂等键已存在。
var ErrDuplicated = errors.New("idempotent: duplicated key")

// Execer 事务执行器接口：兼容 database/sql.Tx 与 go-zero sqlx.Session。
// go-zero 的方法名带 Ctx 后缀，database/sql.Tx 没有这两个方法——
// 需要 database/sql.Tx 时包一层适配器。
type Execer interface {
	ExecCtx(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
}

// RowQuerier 行查询接口：兼容 go-zero SqlConn / Session（scan 风格）。
type RowQuerier interface {
	QueryRowCtx(ctx context.Context, dest any, q string, args ...any) error
}

// Result 携带首次执行的业务 ID。
type Result struct {
	BizID      string
	Duplicated bool
}

// Register 在事务内登记幂等键。
// 用法：业务方在同一事务内先调 Register，再写业务数据；任何一步失败整体回滚。
// 并发插入冲突时返回 Result{Duplicated: true}，调用方携带 BizID 返回原业务对象。
// 注意：并发冲突时调用方应自行查询 biz_id（见 QueryBizID），本函数不做回查。
func Register(ctx context.Context, tx Execer, bizType, idemKey, bizID string) (Result, error) {
	_, err := tx.ExecCtx(ctx,
		`INSERT INTO idempotent_key (biz_type, idem_key, biz_id) VALUES (?, ?, ?)`,
		bizType, idemKey, bizID,
	)
	if err != nil {
		if IsDuplicateEntry(err) {
			return Result{Duplicated: true}, nil
		}
		return Result{}, err
	}
	return Result{BizID: bizID}, nil
}

// QueryBizID 查询幂等键对应的业务 ID，未命中返回 sql.ErrNoRows。
func QueryBizID(ctx context.Context, q RowQuerier, bizType, idemKey string) (string, error) {
	var bizID string
	err := q.QueryRowCtx(ctx, &bizID,
		`SELECT biz_id FROM idempotent_key WHERE biz_type = ? AND idem_key = ?`,
		bizType, idemKey,
	)
	return bizID, err
}

// IsDuplicateEntry 判断是否 MySQL 1062 Duplicate entry（字符串判定，保持零依赖）。
func IsDuplicateEntry(err error) bool {
	return err != nil && strings.Contains(err.Error(), "Duplicate entry")
}
