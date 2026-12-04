# AGENTS.md

面向 AI 编码 Agent 的项目约定。改代码前先读完本文件。

## 项目概述

途游 AI 客服与呼叫中心平台的 go-zero 后端框架（单体起步，按服务拆分演进）。
需求与设计依据见仓库上级目录的《项目需求文档》《项目深度分析》，本文只写工程约定。

## 环境准备

```bash
go install github.com/zeromicro/go-zero/tools/goctl@latest
docker compose -f deploy/docker-compose.yml up -d   # MySQL 8 / Redis 7 / Kafka
```

## 常用命令

```bash
# 启动本地依赖（MySQL 8 / Redis 7 / Kafka，首次启动自动建表）
docker compose -f deploy/docker-compose.yml up -d

# 启动服务
go run gateway.go -f etc/gateway-api.yaml

# 编译 + 静态检查（提交前必须全过）
go build ./... && go vet ./... && gofmt -l .

# API 变更后重新生成代码
goctl api go -api api/gateway.api -dir .

# 测试
go test ./... -count=1
```

goctl 未安装时执行上面的安装命令。

## 硬性规则（违反即返工）

1. **API 是唯一事实来源**：增删改接口只改 `api/gateway.api`，然后跑 goctl 重新生成。禁止手改 `internal/handler/` 与 `internal/types/` 下的生成文件。
2. **工单状态只能走状态机**：所有状态变更调 `common/statemachine.Transition`（条件更新 + 版本号 + 审计同事务）。禁止在任何 logic 里直接 UPDATE ticket 的 status 字段。新增迁移先改 `statemachine.go` 的迁移表，不改调用方。
3. **写操作必须幂等**：创建/认领/解决/关闭/重开/通知/审批全部走 `common/idempotent`，幂等键随请求携带，事务内先 Register 再写业务。
4. **并发控制只加版本号**：抢单、状态流转用单条条件 UPDATE 判影响行数。禁止先查后改、禁止引入分布式锁替代条件更新。
5. **审计只追加**：`audit_log` 相关代码只允许 INSERT/SELECT；关键动作（状态迁移、审批、身份操作、高敏解锁、AI 拦截）必须发 `auditx.Event`。
6. **权限三层校验**：鉴权中间件只验游戏侧 JWT；数据范围（坐席只能看自己的工单）在各 logic 内校验，不能只靠前端隐藏按钮。
7. **AI 红线**：AI 相关输出必须过越权话术检测，不得出现解封承诺、退款金额、时间承诺类话术。

## 代码风格

- Go 1.22+；提交前 `gofmt` 无 diff。
- 错误处理用 go-zero 惯例：logic 层 `logx.WithContext(ctx)`，返回 error 不吞不裹。
- SQL 方法用 Ctx 后缀：`ExecCtx / QueryRowCtx / TransactCtx`（go-zero v1.11 约定）。
- 注释引用需求编号（FR-xx / BR-xx）说明业务依据，不写废话注释。
- 不提交密钥：配置里的 secret 用占位符，真实值走环境变量或密钥管理。

## 目录约定

```
api/gateway.api          # API 定义（唯一事实来源）
common/                  # 跨服务公共机制（幂等/状态机/审计），保持零第三方依赖
internal/logic/          # 业务逻辑，按 group 分包；未实现项用"待实现"注释标记
internal/svc/            # ServiceContext：DB/Redis/状态机/审计在此注入
deploy/schema.sql        # 核心表结构；改表先改这里再改代码
```

各业务模块（session / ai / ticket / approval / agent / verify / notify / audit / upload）
目录下有自己的 AGENTS.md，写该模块的业务规则与禁做项——**就近优先**，改某个模块前先读该目录的文件。

## 待确认事项（改动前先问）

- 审批权限矩阵的具体阈值（业务未定稿，当前为建议默认值）
- 压测峰值目标与容量参数
- 录音/会话保留期限（合规未书面确认）

## 安全注意事项

- 不提交密钥：`etc/gateway-api.yaml` 里的 secret 用占位符，真实值走环境变量或密钥管理。
- 高敏字段（充值明细、封号原因、订单详情）必须先过二次核验再返回明文，接口层校验解锁令牌。
- 审计与身份操作相关代码不允许出现 DELETE/UPDATE `audit_log` 的语句。
- 日志不得打印玩家手机号、订单号等敏感明文，输出前脱敏。

## 提交规范

- 一个 PR 只做一件事；改 schema 必须附 `deploy/schema.sql` 的迁移说明。
- 提交信息格式：`领域: 动作 对象`，例：`ticket: 实现重开窗口校验`。
