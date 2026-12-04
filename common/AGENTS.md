# AGENTS.md — common 公共组件

## 职责范围

幂等（idempotent）、工单状态机（statemachine）、审计（auditx）。被所有业务模块依赖，保持零第三方依赖。

## 构建与开发命令

- Build: `go build ./common/...`
- Test: `go test ./common/... -count=1`
- Lint: `go vet ./common/... && gofmt -l common`

## 代码风格与约定

- 仅标准库；与数据库交互通过接口（Execer / RowQuerier / Txer），兼容 go-zero sqlx.Session。
- 状态机迁移表配置化：默认值在代码里，生产环境由配置中心下发覆盖；改默认值必须同步更新《项目深度分析》文档。
- 幂等组件返回 Duplicated 时由调用方回查 biz_id，组件内不做回查。
- 审计 Emitter 缓冲满返回错误，由接入方告警——组件不做静默丢弃。
- 禁止：在 common 中 import 业务包（internal/...），保持单向依赖；在业务侧复制粘贴状态机/幂等逻辑的变体实现绕过公共组件。

## 备注

- 根 `AGENTS.md` 全局约定同样适用；本文件就近优先，仅覆盖冲突项。


## 环境准备

本目录无独立安装步骤；依赖与 goctl 安装见根 `AGENTS.md` 的「环境准备」。

## 测试指令

见上方「构建与开发命令」中的 Test 一行，在仓库根目录执行。
