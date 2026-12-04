# AGENTS.md — notify 通知模块

## 职责范围

结果通知与回写：游戏内消息 + 短信，状态独立跟踪。对应 FR-NT-01~05、BR-06。

## 构建与开发命令

- Build: `go build ./internal/logic/notify/...`
- Test: `go test ./internal/logic/notify/... -count=1`
- Lint: `go vet ./internal/logic/notify/... && gofmt -l internal/logic/notify`

## 代码风格与约定

- 通知状态独立于工单状态：PENDING / SENT / FAILED / NO_NEED，状态变化留痕。
- 同一任务（幂等键 = 工单 ID + 类型）无论重投多少次只真正发送一次；发送前原子置"发送中"。
- 失败按退避策略 1min / 5min / 30min 重试 3 次；仍失败告警值班并生成人工兜底任务，人工触达后手动标记 SENT（带操作人）。
- 玩家无可用通道时置 NO_NEED 并注明原因，不算失败。
- 自动关单硬校验：通知状态非 SENT/NO_NEED 的工单跳过关闭——不可移除。
- 下游整体故障靠队列积压缓冲，恢复后匀速补发；积压超阈值告警。
- 短信防骚扰：同工单同类型 24 小时最多 2 条。
- 禁止：通知失败后静默丢弃或直接放弃关单；绕过队列同步发送通知。

## 备注

- 根 `AGENTS.md` 全局约定同样适用；本文件就近优先，仅覆盖冲突项。


## 环境准备

本目录无独立安装步骤；依赖与 goctl 安装见根 `AGENTS.md` 的「环境准备」。

## 测试指令

见上方「构建与开发命令」中的 Test 一行，在仓库根目录执行。
