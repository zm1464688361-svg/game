# AGENTS.md — session 会话模块

## 职责范围

C 端会话初始化、消息收发、转人工。对应 FR-CH-01/04、FR-AI-05（C1/C2/C7）。

## 构建与开发命令

- Build: `go build ./internal/logic/session/...`
- Test: `go test ./internal/logic/session/... -count=1`
- Lint: `go vet ./internal/logic/session/... && gofmt -l internal/logic/session`

## 代码风格与约定

- 建会话必须幂等（键：账号 ID + 渠道 + 活跃窗口），重复请求复用原会话。
- 消息落库先于推送；每条消息带幂等键（会话 ID + 客户端序号），弱网重发不产生重复消息。
- 转人工只能进一线队列——路由目标在接口层写死，禁止任何分支直达主管/审批人。
- 坐席接单即 AI 永久静默：本会话内 AI 不再回复，未送达的 AI 排队消息作废。
- 断线补偿按最后消息 ID 增量拉取，不做全量重发。
- 禁止：跳过敏感词拦截直接进 AI 处理；在会话层缓存玩家密码类凭证（客服侧只持有游戏侧票据）。

## 备注

- 根 `AGENTS.md` 全局约定同样适用；本文件就近优先，仅覆盖冲突项。


## 环境准备

本目录无独立安装步骤；依赖与 goctl 安装见根 `AGENTS.md` 的「环境准备」。

## 测试指令

见上方「构建与开发命令」中的 Test 一行，在仓库根目录执行。
