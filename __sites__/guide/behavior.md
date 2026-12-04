# 行为契约

ghx 的行为是有明确约定的，脚本里可以放心依赖。

## 幂等

如果目标状态等于当前状态：

- 输出 `already <state>`
- 退出码 `0`
- 不发送任何写请求，也不发送额外读请求

例如重复执行 `ghx visibility public`，第二次只会输出 `already public`。

## Dry-run

`-D` / `--dry-run` 只打印请求：

- API 请求打印 `METHOD /path` 和缩进后的 JSON body
- `gh repo edit` 打印完整命令行
- 零网络调用，不改变任何仓库设置

适合先确认变更内容再真正执行。

## 404 即未开启

GitHub 在 Pages 或 Actions 权限未开启时返回 404。ghx 将其视为 `disabled` 状态，而不是错误。

## token 与认证

ghx 只通过 `gh` 调用 GitHub API，复用 `gh auth login` 的凭据，不读取或存储额外 token。

少数设置必须通过 `gh repo edit`：

- 可见性：`--visibility X --accept-visibility-change-consequences`
- Website：`--homepage <url>`，空字符串表示清除

## 退出码

| 退出码 | 含义 |
| --- | --- |
| `0` | 成功，或已经是目标状态 |
| `1` | 参数或使用错误 |
| `2` | `gh` 或 GitHub API 失败 |

## 范围之外

- 不做批量操作或 `--repos` glob
- 不做 `ghx.yaml` 声明式收敛
