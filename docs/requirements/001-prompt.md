# GHX 开发任务说明

## 一、项目定位

gh（GitHub CLI）是无状态的 RPC 客户端：一次一个仓库、一次一个动作，不知道当前状态，重复执行没有保障，很多仓库设置项还藏在 gh api 后面。

ghx 只做一件事：把「对当前仓库的常用设置操作」变成一条命令。核心是两点，不做批量、不做配置文件、不做声明式收敛：

1. 一键化：把需要记 API 路径和 body 的操作收成 `ghx <功能> <动作>`。
2. 幂等 + 可预览：已经是目标状态就打印 `already <state>` 退出 0，不重复发请求；所有写操作支持 `--dry-run`，只打印方法和 body。

source of truth 永远是 GitHub 上的当前状态，不落任何本地状态文件。

## 二、命令面（全部作用于当前仓库）

- `ghx status`（别名 `st`）：一屏概览，visibility、Pages 是否开启及访问地址、默认分支、topics、Actions 是否开启。默认表格，`-o json` 输出机器可读。
- `ghx visibility [public|private|internal]`（别名 `vis`）：不带参数就是查看，带参数就是修改。
- `ghx pages [enable|disable|status]`（别名 `pg`）：enable 支持 `--branch` 与 `--path`（默认 `main` / `/`），`--build-type legacy|workflow`（默认 legacy）。
- `ghx topics [list|add|rm]`（别名 `tp`）：`add` / `rm` 接受逗号分隔或多次传值。
- `ghx doctor`（别名 `doc`）：诊断 gh 是否安装及版本、auth scopes、origin 解析是否成功、剩余限流。

不要再加别的子命令，也不要引入 get/set 这种通用字段分发。

## 三、实现规则（最容易写出「假成功」的地方）

1. 读写一律走 `gh api` 拿 JSON，禁止解析 gh 的人类可读输出。唯一例外：visibility 必须走 `gh repo edit --visibility X --accept-visibility-change-consequences`，缺这个 flag 不会真正生效。
2. `GET repos/{o}/{r}/pages` 在 Pages 未开启时返回 404，必须当作「未开启」状态，而不是错误。`GET repos/{o}/{r}/actions/permissions` 同理（404 视为默认关闭）。
3. 幂等判定写在应用前：先读当前状态，与目标一致就直接打印 `already ...` 返回，别先发再回滚。
4. `--dry-run` 下不得发出任何网络请求，只打印 `METHOD /path` 和完整 body。
5. 403 且 `x-ratelimit-remaining: 0`：按 `x-ratelimit-reset` 退避后重试一次；403 报 `Resource not accessible`：提示 `gh auth refresh -s repo,workflow` 并终止，不重试。
6. 退出码固定：0 成功或已是目标状态，1 参数错误，2 gh/API 失败。gh 的 stderr 原样透传，不要吞掉。

## 四、目录结构

```text
main.go              入口，仅调用 cmd.Execute()
cmd/root.go          根命令（已有，保留 version 注入与 banner）
cmd/status.go        概览
cmd/visibility.go    可见性
cmd/pages.go          Pages 开关
cmd/topics.go         topics 增删查
cmd/doctor.go         环境自检
internal/ghapi/      封装 gh：Run、GetJSON、Mutate(method, path, body, dryRun)
internal/repo/       origin 解析成 owner/repo，兼容 git@ 与 https 两种写法
internal/ui/         表格与 JSON 渲染
```

命令之间只共享 `internal/ghapi` 与 `internal/repo`，不为每个功能建独立抽象层。

## 五、必须遵守本仓库（golang-cli-template）的既有约定

- 命令用 Cobra，配置用 Viper，界面文案写进 `internal/config/assets/strings.yml`，不在代码里硬编码帮助文本。
- 每个子命令都要有 `Aliases` 短名；所有 flag 必须用 `StringP` / `BoolP` / `IntP` 这类带短名的定义，不允许出现无短名的 flag。
- 版本号通过 `-ldflags -X cmd.version` 注入，构建统一走 justfile（`just start` / `just build` / `just install`），不要新增 Makefile 或 npm 构建脚本。
- 改完同步 `README.md` 与 `llms.txt`；`docs/` 下新文档按 `NNN-标题.md` 三位编号续排。
- 测试从简：只给 origin 解析、幂等判定分支、参数校验写表驱动测试，gh 执行器全部 fake，测试零网络。
- 依赖不新增，cobra 与 viper 已在 go.mod 中；不要升级 Go 版本，不要引入 GitHub SDK。

## 六、验收标准

1. `go build ./...` 与 `go test ./...` 全绿。
2. 在真实私有仓库上：`ghx status` 正确显示 visibility 与 pages=disabled。
3. `ghx pages enable` 首次成功并回显访问地址；第二次输出 `already enabled` 且 `--dry-run` 可见零请求。
4. `ghx visibility public --dry-run` 打印完整的 `gh repo edit ... --accept-visibility-change-consequences` 命令，不实际改动。
5. `ghx topics add cli,golang` 后 `ghx topics list` 能查到；重复 add 输出 `already present`。
6. README 与 llms.txt 里的示例可直接复制执行。
