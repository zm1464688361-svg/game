# AGENTS.md — upload 附件模块

## 职责范围

附件预签名直传与校验。对应 FR-CH-05。

## 构建与开发命令

- Build: `go build ./internal/logic/upload/...`
- Test: `go test ./internal/logic/upload/... -count=1`
- Lint: `go vet ./internal/logic/upload/... && gofmt -l internal/logic/upload`

## 代码风格与约定

- 预签名 URL 直传对象存储，文件不过应用服务器；URL 有效期默认 10 分钟。
- 类型白名单：jpg / png / webp；单文件 ≤ 10MB；超限前端先压缩，仍超限拒绝。
- 上传完成回调校验内容（服务端探测类型 / 大小 / 风控扫描），生成缩略图与文件哈希。
- 附件元数据（路径、哈希、大小、上传者）落库并绑定会话/工单 ID。
- 风控扫描不通过的附件删除并提示重传，留拦截记录。
- 禁止：按客户端声明的 Content-Type 放行；工单关闭后附件立即物理删除（走保留期清理任务，清理留痕）。

## 备注

- 根 `AGENTS.md` 全局约定同样适用；本文件就近优先，仅覆盖冲突项。


## 环境准备

本目录无独立安装步骤；依赖与 goctl 安装见根 `AGENTS.md` 的「环境准备」。

## 测试指令

见上方「构建与开发命令」中的 Test 一行，在仓库根目录执行。
