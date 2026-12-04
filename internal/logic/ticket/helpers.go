// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package ticket

import (
	"context"

	"tuyou-support/common/auditx"
)

// 包内公共辅助函数。

// agentIDFromCtx 从鉴权中间件注入的请求头取操作人。
// TODO: 中间件完成 JWT 校验后写入 X-User-Id / X-User-Role。
func agentIDFromCtx(ctx context.Context) string {
	if v, ok := ctx.Value("X-User-Id").(string); ok {
		return v
	}
	return ""
}

func auditEvent(operator, action, object, after string) auditx.Event {
	return auditx.Event{
		Operator: operator,
		Role:     "agent",
		Action:   action,
		Object:   object,
		After:    after,
	}
}
