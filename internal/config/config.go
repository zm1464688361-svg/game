// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf

	MySQL struct {
		DataSource string
	}

	Redis redis.RedisConf

	Kafka struct {
		Brokers []string
		// 生产环境使用 github.com/zeromicro/go-queue/kq 的 KqPusherConf/KqConf
		TicketEventTopic string // 工单事件（状态迁移/通知/审计）
	}

	JwtAuth struct {
		AccessSecret string // 与游戏侧登录态签发方一致，客服侧只校验
		AccessExpire int64
	}

	Upload struct {
		OssBucket            string
		PresignExpireSeconds int
	}

	Ai struct {
		NluEndpoint   string  // 意图识别服务地址（独立部署）
		LlmEndpoint   string  // OpenAI 兼容接口地址
		HighThreshold float64 // 直答阈值
		LowThreshold  float64 // 转人工阈值
	}

	Sla struct {
		WarningRatio float64 // 预警点（剩余比例），默认 0.25
	}
}
