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

## 命令

| 命令 | 别名 | 用途 |
| --- | --- | --- |
| `ghx status` | `st` | 查看可见性、Pages、Actions、默认分支与 topics |
| `ghx visibility [public\|private\|internal]` | `vis` | 查看或修改可见性 |
| `ghx pages [enable\|disable\|status]` | `pg` | 管理 Pages，`-t workflow` 使用 Actions 构建 |
| `ghx home [show\|<url>\|pages\|clear]` | `hp` | 查看或设置 Website |
| `ghx topics [list\|add\|rm]` | `tp` | 管理 topics |
| `ghx doctor` | `doc` | 检查 gh、认证、origin 与速率限制 |

全局参数：`-D, --dry-run` · `-o, --output text|json` · `-R, --repo owner/repo`

## 示例

```sh
ghx status -o json
ghx visibility public -D          # 只打印，不执行
ghx pages enable -t workflow
ghx home pages
ghx topics add -n cli,golang
```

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
