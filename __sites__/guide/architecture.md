# 架构

```text
main.go
  └── cmd/             Cobra 命令与参数解析
        ├── root.go    根命令、全局 flag、registerCommands
        ├── status.go
        ├── visibility.go
        ├── pages.go
        ├── home.go
        ├── topics.go
        └── doctor.go
        │
        └── internal/
              ├── config/   Viper + go:embed 加载 strings.yml
              ├── ghapi/    唯一调用 gh 的地方
              ├── repo/     origin 解析（scp / https / ssh:// / Enterprise）
              └── ui/       表格与 JSON 渲染
```

## 分层原则

- `cmd/*.go` 只处理参数、判断 noop、选择输出，不直接发 HTTP
- `internal/ghapi` 是唯一 shell out 到 `gh` 的包，提供 `JSON` / `Mutate` / `Exec`
- `internal/repo` 负责从不同格式的 remote 中解析出 `Ref`，并生成 API path
- `internal/ui` 统一表格（`tabwriter`）与 JSON（两空格缩进）输出

## 错误处理

`ghapi` 对 `gh` 的输出做分类：

- `404` → `ErrNotFound`，上层按“未开启”处理
- `Resource not accessible` → `ErrScope`
- `rate limit` → `ErrRateLimit`，等待重置后重试一次

这些错误最终映射为退出码 2。

## 配置与文案

帮助文本和提示语放在 `internal/config/assets/strings.yml`，通过 `go:embed` 打进二进制，由 Viper 读取。版本号通过 `-ldflags "-X cmd.version=<ver>"` 注入。
