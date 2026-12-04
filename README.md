# 途游 AI 客服与呼叫中心 go-zero 框架

基于 go-zero v1.11 的单体起步框架：一个 `gateway-api` REST 服务承载全部端点，
公共机制（幂等 / 状态机 / 审计）沉淀在 `common/`，后续按服务拆分（session / ticket / ai / notify）
时直接把 logic 迁到独立 RPC 服务，`.api` 文件是唯一事实来源。

## 目录结构

```
tuyou-support-go/
├── api/gateway.api            # API 定义（9 组约 30 个端点，goctl 据此生成代码）
├── gateway.go                 # 服务入口（goctl 生成）
├── etc/gateway-api.yaml       # 配置：MySQL/Redis/Kafka/JWT/AI 阈值
├── common/                    # 项目级公共机制
│   ├── idempotent/            # 幂等：幂等表唯一索引（BR-05）
│   ├── statemachine/          # 工单状态机：条件更新+版本号+审计同事务（FR-WO-04）
│   └── auditx/                # 审计：异步批量、只 INSERT（FR-WO-11）
├── internal/
│   ├── config/                # goctl 生成 + 项目扩展（MySQL/Redis/Kafka/AI/SLA）
│   ├── handler/               # goctl 生成，按 group 分目录（session/ai/ticket/approval/agent/verify/notify/audit/upload）
│   ├── logic/                 # 业务逻辑层（建单幂等、抢单条件更新已实现，其余 TODO）
│   ├── middleware/            # 登录态校验（客服侧不持密码，只验游戏侧 JWT）
│   ├── svc/                   # ServiceContext：DB/Redis/状态机/审计
│   └── types/                 # 请求响应类型（goctl 生成）
└── deploy/
    ├── schema.sql             # 核心表：ticket/idempotent_key/ticket_event/audit_log/approval/notify_task/agent
    └── docker-compose.yml     # MySQL 8.0 + Redis 7 + Kafka 3.7
```

## 快速开始

```bash
# 0. 前置：安装 goctl（API 定义变更后需要）
go install github.com/zeromicro/go-zero/tools/goctl@latest

# 1. 起本地依赖（含建表脚本）
docker compose -f deploy/docker-compose.yml up -d

# 2. 启动服务
go run gateway.go -f etc/gateway-api.yaml
```

## 已实现的核心机制（对应深度分析文档）

| 机制 | 位置 | 说明 |
|---|---|---|
| 幂等 | `common/idempotent` + `logic/ticket/createticketlogic.go` | 幂等表唯一索引；并发插入冲突返回原工单 |
| 抢单 | `logic/ticket/claimticketlogic.go` | 单条条件 UPDATE，影响行数判定，无分布式锁 |
| 状态机 | `common/statemachine` | 迁移表配置化；条件更新+版本号+审计同事务；冲突返回 ErrConflict |
| 审计 | `common/auditx` | 事件式异步批量写；表只允许 INSERT |
| 鉴权 | `internal/middleware` | 只验游戏侧 JWT，注入 X-User-Id/X-User-Role |

## 关键设计决策

1. **`.api` 是唯一事实来源**：改接口先改 `api/gateway.api`，再 `make api-gen`，手工不改 handler/types。
2. **outbox 模式**：工单事件先落 `ticket_event` 表（事务内），消费者投递 Kafka，保证事件不丢。
3. **配置快照**：SLA 属"新工单生效"型配置，建单时写入 `ticket.sla_snapshot`。
4. **权限硬隔离**：审批人界面无联系玩家入口，是后端接口层不存在，不是前端隐藏。

## 待实现（TODO 标注处）

- Kafka 生产者/消费者接入（github.com/zeromicro/go-queue/kq）
- 路由分派服务（优先级老化 + 高优 60% 容量上限）
- SLA 延迟队列检查点
- JWT 校验落地 + 数据范围校验（坐席只能看自己的工单）
- AI 网关（NLU/LLM HTTP 客户端 + 越权话术拦截）
- WebSocket 实时推送（消息通道 + 队列变更 + 来电弹屏）
- 其余 logic：release/transfer/escalate/resolve/reopen/confirm、审批、核验、审计查询
