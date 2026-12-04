# 开发

## 常用命令

```sh
just start status       # 不构建，直接运行
go test ./...           # 离线测试，gh 通过 Runner 模拟
just build-unix-like    # 构建 dist/ghx 与 dist/ghx-linux-amd64
just install            # 构建并软链到 /usr/local/bin
```

## 测试策略

个人工具从简：只为表达式生成等纯逻辑写表驱动测试，其余依赖手动 dry-run 验证。

```sh
go test -v ./...
go test ./internal/config
```

## 新增命令

1. 在 `cmd/` 下新增 Cobra 命令文件
2. 在 `cmd/root.go` 的 `registerCommands` 中注册
3. 为命令添加别名（`Aliases: []string{"xx"}`）
4. 所有 flag 使用 `StringP` / `BoolP` / `IntP` 等带短名的 `P` 系列方法
5. 文案写入 `internal/config/assets/strings.yml`
6. 同步更新 `README.md`、`llms.txt` 和本站点

## 文档站点

文档源文件在仓库根目录的 `__sites__/`，本项目不使用顶层 `docs/` 存站点内容（原有 `docs/` 是设计文档）。

```sh
pnpm docs           # 本地开发：rspress dev __sites__
pnpm docs:build     # 构建：rspress build __sites__ --base /ghx/
pnpm docs:preview
```

Rspress 通过全局安装提供，项目里不安装本地 Node 依赖：

```sh
pnpm add -g @rspress/core
```

`.github/workflows/docs.yml` 在 push 到 `main` 时构建文档并发布到 GitHub Pages。
