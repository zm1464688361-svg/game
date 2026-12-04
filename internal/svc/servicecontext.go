// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/rest"

	"tuyou-support/common/auditx"
	"tuyou-support/common/statemachine"
	"tuyou-support/internal/config"
	"tuyou-support/internal/middleware"
)

type ServiceContext struct {
	Config         config.Config
	AuthMiddleware rest.Middleware

	DB    sqlx.SqlConn // 工单主库（条件更新/幂等/审计）
	Redis *redis.Redis // 缓存、限流、幂等键兜底
	State *statemachine.Machine
	Audit auditx.Emitter
	// Producer kafka.Producer // 工单事件生产者，Kafka 部署后启用
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.MySQL.DataSource)

	rds := redis.MustNewRedis(c.Redis)

	auditEmitter := auditx.NewChannelEmitter(1024)
	auditEmitter.Sink = func(_ context.Context, batch []auditx.Event) error {
		// TODO: 批量 INSERT audit_log（生产环境改为 Kafka 消费者执行）
		logx.Debugf("audit batch flushed: %d events", len(batch))
		return nil
	}

	return &ServiceContext{
		Config:         c,
		AuthMiddleware: middleware.NewAuthMiddleware(c).Handle,
		DB:             conn,
		Redis:          rds,
		State:          statemachine.New(),
		Audit:          auditEmitter,
	}
}
