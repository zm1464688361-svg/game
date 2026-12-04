# AGENTS.md — approval 审批模块

## 职责范围

解封/退款/重大投诉的"主管复核 → 审批人终审"双级审批。对应 FR-WO-08、BR-07。

## 构建与开发命令

- Build: `go build ./internal/logic/approval/...`
- Test: `go test ./internal/logic/approval/... -count=1`
- Lint: `go vet ./internal/logic/approval/... && gofmt -l internal/logic/approval`

## 代码风格与约定

- 高风险判断依据工单类型的 high_risk 标记，不依赖人工记忆。
- 审批路径由权限矩阵（类型 × 金额档 × 玩家等级）查表生成；矩阵未覆盖的组合一律走最高层级链——宁严勿松，兜底不可关闭。
- 审批人操作仅三个动作：通过 / 驳回 / 补料；接口层不存在任何联系玩家的端点。
- 通过后结论回写工单并生成一线执行任务，执行完成才允许 RESOLVED。
- 驳回回 PROCESSING 必须附原因；补料转 PENDING_PLAYER 并暂停 SLA。
- 每级 SLA（复核 2h / 终审 4h）进延迟队列，超时告警并提示上级/组长，不允许无限等待。
- 审批操作带幂等键；意见、依据、金额档、操作人、耗时全部写审计。
- 矩阵属高风险配置：修改需双人复核、变更留痕、支持回滚。
- 禁止：任何代码路径跳过复核直接终审，或跳过终审直接生效。

## 备注

- 根 `AGENTS.md` 全局约定同样适用；本文件就近优先，仅覆盖冲突项。


## 环境准备

本目录无独立安装步骤；依赖与 goctl 安装见根 `AGENTS.md` 的「环境准备」。

## 测试指令

见上方「构建与开发命令」中的 Test 一行，在仓库根目录执行。
