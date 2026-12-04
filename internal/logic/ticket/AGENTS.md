# AGENTS.md — ticket 工单模块

## 职责范围

工单全生命周期：创建、状态流转、接单转派、升级、重开关闭。对应 FR-WO-01~11、BR-02/03/04/05，全项目规则最重的模块。

## 构建与开发命令

- Build: `go build ./internal/logic/ticket/...`
- Test: `go test ./internal/logic/ticket/... -count=1`
- Lint: `go vet ./internal/logic/ticket/... && gofmt -l internal/logic/ticket`

## 代码风格与约定

- 建单幂等键：渠道 + 玩家 + 类型 + 时间窗；事务内先登记幂等键再插工单；并发冲突返回原工单。
- 状态变更只走 `common/statemachine.Transition`；新增迁移改状态机迁移表，不改调用方。
- 抢单/释放/派单一律单条条件 UPDATE 判影响行数，禁止先查后改。
- 升级必须四要素齐备（问题描述、证据、已尝试方案、卡点），缺一拒绝；只能向上一级，禁止越级。
- 重开校验：30 天窗口 + 次数 ≤ 3；重开是动作不是新工单，保留历史；次数 > 3 强制路由主管。
- 玩家确认窗口 72 小时；自动关单前置：通知状态 ∈ {SENT, NO_NEED}，硬校验，不可绕过。
- 转等待补料（PENDING_PLAYER）必须触发 SLA 暂停事件。
- 类型决定模板/SLA/路由/是否高风险；类型变更留痕并重算 SLA 与路由。
- 优先级叠加等待老化；高优队列占比超 60% 时跳过高优派单（强制，不可关闭）。
- 禁止：任何 logic 直接 UPDATE ticket 的 status / version / assignee 而不经状态机；把玩家重复提交拆成多张工单。

## 备注

- 根 `AGENTS.md` 全局约定同样适用；本文件就近优先，仅覆盖冲突项。


## 环境准备

本目录无独立安装步骤；依赖与 goctl 安装见根 `AGENTS.md` 的「环境准备」。

## 测试指令

见上方「构建与开发命令」中的 Test 一行，在仓库根目录执行。
