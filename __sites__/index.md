---
title: ghx
description: 一行命令，幂等设置 GitHub 仓库
---

# ghx

基于 `gh` 的 Go CLI，把常见仓库设置变成可重复执行、可预览、可读回的命令。复用本机 `gh` 认证，不保存 token。

## 安装

```sh
just install
# 或只构建当前平台
just macos-build
./dist/ghx --help
```

## 命令速查

| 命令 | 别名 | 用途 |
| --- | --- | --- |
| `ghx status` | `st` | 查看可见性、Pages、Actions、默认分支与 topics |
| `ghx visibility [public\|private\|internal]` | `vis` | 查看或修改可见性 |
| `ghx pages [enable\|disable\|status\|home\|<url>\|clear]` | `pg` | 管理 Pages 与 Website，`home` 用 Pages URL |
| `ghx topics [list\|add\|rm]` | `tp` | 管理 topics |
| `ghx doctor` | `doc` | 检查 gh、认证、origin 与速率限制 |

全局参数：`-D, --dry-run` · `-o, --output text|json` · `-R, --repo owner/repo`

## 命令示例

### status

```sh
ghx status                      # 查看当前 origin 仓库
ghx st -o json                  # JSON 输出，便于 jq 处理
ghx status -R aric-go/ghx       # 指定仓库
```

文本输出包含 `repo` / `visibility` / `default branch` / `pages` / `homepage` / `actions` / `topics`。Pages 或 Actions 未开启时显示 `disabled`，不会报 404。

### visibility

```sh
ghx vis                         # 只看当前可见性
ghx visibility public           # 改为 public
ghx visibility private -R a/b   # 改指定仓库
ghx visibility public -D        # 只打印 gh repo edit 命令，不执行
```

写操作通过 `gh repo edit <repo> --visibility X --accept-visibility-change-consequences` 完成。已是目标状态时输出 `already public`，不发请求。

### pages

```sh
ghx pages                              # Pages 状态 + Website
ghx pg status                          # 查看状态与 URL
ghx pages status -o json               # JSON 输出
ghx pages enable -t legacy -b main -p /  # 从 main:/ 构建
ghx pages enable -b main -p /docs       # 从 main:/docs 构建
ghx pages enable -b gh-pages            # 从 gh-pages:/ 构建
ghx pages enable -t workflow           # 切换为 GitHub Actions 构建
ghx pages disable                      # 关闭 Pages
ghx pages enable -b main -p /docs -D   # 预览要发送的 PATCH body
```

`-t` 默认是 `legacy`；`-b` / `-p` 只对 legacy 生效。Pages 已开启时，显式传 `-b` / `-p` / `-t` 会用 `PATCH .../pages` 切换来源；来源一致则输出 `already enabled`，不带这些参数则保持现状。未开启 Pages 时 `status` 输出 `disabled`。

Website 也由 `pages` 管理：

```sh
ghx pages home                  # 把 Website 设为本仓库 Pages URL
ghx pages https://example.com   # 设为任意 URL
ghx pages clear                 # 清空 Website
ghx pages home -D               # 预览 gh repo edit 命令
```

`home` 要求 Pages 已开启且已有 URL，否则会提示先执行 `ghx pages enable`。比较 URL 时忽略结尾斜杠，不会反复写入。

### topics

```sh
ghx tp                          # 列出 topics，逗号分隔
ghx topics -o json              # JSON 数组
ghx topics add -n cli,golang    # 添加多个
ghx topics add cli golang       # 也可以直接跟参数
ghx topics rm -n cli            # 移除
ghx topics add -n cli -D        # 预览 PUT body
```

名称会自动转小写、去空白、排序，最多 20 个。无变化时输出 `already present` 或 `already absent`。

### doctor

```sh
ghx doctor                      # 检查本机环境
ghx doc -R aric-go/ghx          # 同时验证指定仓库的解析
```

依次检查 `gh` 是否可用、登录状态、`origin` remote 和 API 剩余额度。输出级别为 `ok` / `warn` / `fail`，存在 `fail` 时退出码为 `2`。

## 约定

- 幂等：已是目标状态时输出 `already ...` 并退出 `0`，不发请求
- `-D` 零网络调用，只打印将要发送的请求
- 404 表示 Pages 或 Actions 未开启，不视为错误
- 退出码：`0` 成功 · `1` 参数错误 · `2` gh/API 失败

## 开发

```sh
just start status
go test ./...
pnpm docs            # 需要全局 @rspress/core
```

文档源只有一个文件：`__sites__/index.md`，线上地址 <https://aric-go.github.io/ghx/>。
