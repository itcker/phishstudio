# 贡献指南

感谢愿意为本项目提交改进。

## 开始之前

- 本项目的定位是**授权范围内的安全意识培训 / 钓鱼演练平台**，不接受用于绕过安全防护、免杀等方向的改动。
- 安全问题请走 [SECURITY.md](SECURITY.md)，不要直接开公开 Issue。

## 开发环境

- Go 1.26+（`go.mod` 为 1.26）
- Node.js 20+（前端资源构建）
- CGO 编译环境（go-sqlite3 依赖）

```bash
# 1. 安装依赖并构建前端资源（static/js/dist、static/css/dist 不入库，需先生成）
npm ci
npm run build

# 2. 编译与测试
go build -mod=vendor -o build/gophish .
go test -mod=vendor -count=1 ./...
```

## 代码规范

- 提交前请运行 `make fmt-check`（或 `gofmt -w`）确保格式一致。
- 新增后端逻辑请附单元测试；测试不得依赖真实外网。
- 前端改动需重新执行 `npm run build`。
- 依赖保持 `vendor/` 目录同步（`go mod vendor`）。

## 提交 PR

1. 从 `main` 新建分支，分支名如 `fix/xxx`、`feat/xxx`。
2. 只做一件事，变更说明清楚。
3. PR 描述里写：改了什么、为什么改、如何验证（命令或截图）。
4. 等 CI（fmt / vet / test / build）通过。

## 文档

- 修改配置项、接口或部署方式时，同步更新 README。
- 更新功能时在 [CHANGELOG.md](CHANGELOG.md) 的 Unreleased 段补一行。

## 贡献许可（DCO）

提交 PR / Patch 前请确认：

1. 你拥有该贡献的著作权，内容不包含来自第三方的受限代码；
2. 使用 `git commit -s` 签署 [Developer Certificate of Origin](https://developercertificate.org/)（DCO）；
3. 同意你的贡献按 AGPL-3.0 发布，并授权维护者以 AGPL-3.0 与商业许可双许可方式再发布。

如不同意上述条款，请不要提交代码，可先开 Issue 讨论。
