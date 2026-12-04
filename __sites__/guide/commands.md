# 命令参考

所有命令默认作用于当前目录的 `origin` 仓库，可用全局 `-R, --repo owner/repo` 覆盖。

## 全局参数

| 参数 | 说明 |
| --- | --- |
| `-D, --dry-run` | 只打印将要发送的请求，不产生网络调用 |
| `-o, --output text\|json` | 输出格式，默认 `text` |
| `-R, --repo owner/repo` | 指定目标仓库，默认从 `origin` 解析 |
| `-h, --help` | 查看帮助 |

## `ghx status`（别名 `st`）

读取仓库当前设置。

```sh
ghx status
ghx status -o json
```

字段：`repo`、`visibility`、`default_branch`、`homepage`、`pages`、`pages_url`、`actions`、`topics`。Pages 或 Actions 未开启时显示 `disabled`，不会报 404 错误。

## `ghx visibility [public|private|internal]`（别名 `vis`）

不带参数时显示当前可见性；带参数时修改。

```sh
ghx visibility
ghx visibility private
ghx visibility public -D
```

写操作通过 `gh repo edit <repo> --visibility X --accept-visibility-change-consequences` 完成。

## `ghx pages [enable|disable|status]`（别名 `pg`）

```sh
ghx pages status
ghx pages enable -t workflow
ghx pages enable -t legacy -b main -p /
ghx pages disable
```

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `-t, --build-type` | `legacy` | `legacy` 从分支/路径构建，`workflow` 由 GitHub Actions 构建 |
| `-b, --branch` | `main` | legacy 模式的源分支 |
| `-p, --path` | `/` | legacy 模式的源路径 |

## `ghx home [show|<url>|pages|clear]`（别名 `hp`）

管理仓库的 Website 字段。

```sh
ghx home                    # 等价于 show
ghx home pages              # 使用本仓库 Pages URL
ghx home https://example.com
ghx home clear
```

`pages` 需要 Pages 已开启且已有 URL；否则会提示先执行 `ghx pages enable`。比较 URL 时忽略结尾斜杠，避免反复写入。

## `ghx topics [list|add|rm]`（别名 `tp`）

```sh
ghx topics
ghx topics add -n cli,golang
ghx topics rm -n cli
```

`-n, --names` 支持逗号分隔或重复传入。名称会自动转小写、去空白、排序，最多 20 个。

## `ghx doctor`（别名 `doc`）

检查 `gh` 是否可用、登录状态、`origin` 远程和 API 速率限制。

```sh
ghx doctor
```

输出级别：`ok` / `warn` / `fail`。存在 `fail` 时以退出码 2 结束。
