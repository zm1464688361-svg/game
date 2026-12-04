# AGENTS.md — audit 审计模块

## 职责范围

全量操作审计的记录与查询。对应 FR-WO-11、BR-08。

## 构建与开发命令

- Build: `go build ./internal/logic/audit/...`
- Test: `go test ./internal/logic/audit/... -count=1`
- Lint: `go vet ./internal/logic/audit/... && gofmt -l internal/logic/audit`

## 代码风格与约定

- 审计表只允许 INSERT / SELECT：代码中禁止出现任何针对 audit_log 的 UPDATE / DELETE。
- 纳管动作清单（新增动作必须加入）：状态迁移、审批、身份归一/合并、高敏解锁、AI 拦截、通知发送、坐席状态变更。
- 事件格式固定：操作人、角色、动作、对象、前值、后值、渠道、幂等键、时间——schema 改动需评审。
- 事件在业务事务内发出，异步批量落库；消费失败重试，持续失败切同步写降级开关。
- 查询权限限质检与管理角色；查询行为本身生成审计记录。
- 事件重投靠幂等键去重，不允许重复落库。
- 禁止：业务模块绕过 `common/auditx.Emitter` 直接写审计表；为性能丢弃审计事件（缓冲满必须告警，不允许静默丢弃）。

## 备注

- 根 `AGENTS.md` 全局约定同样适用；本文件就近优先，仅覆盖冲突项。


## 环境准备

本目录无独立安装步骤；依赖与 goctl 安装见根 `AGENTS.md` 的「环境准备」。

## 测试指令

见上方「构建与开发命令」中的 Test 一行，在仓库根目录执行。
