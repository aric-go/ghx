# CLAUDE.md

本文件为 Claude Code（claude.ai/code）在此仓库中工作时提供指导。

## 项目概述

GHX 是基于 Cobra 构建的 Go CLI，在 gh（GitHub CLI）之上提供幂等、批量、声明式的仓库设置能力（visibility、Pages、topics、rulesets 等）。项目使用 Go 1.27.0，配置由 Viper 从内嵌 strings.yml 加载。

## 开发命令

### 构建与运行
```shell
# 运行应用
just start

# 构建当前平台（macOS）
just build

# 针对特定平台构建
just build-linux
just build-windows

# 带 version 标志运行
just start --version

# 本机安装/卸载（构建 + 软链到 /usr/local/bin，b 为 install 简写）
just install
just b
just uninstall

# 编译最新产物并上传到微云
just deploy-linux
just deploy-windows

# 仅上传产物到微云
just upload-linux
just upload-windows
```

### 测试
```shell
# 运行所有测试
go test ./...

# 带详细输出运行测试
go test -v ./...

# 运行指定包的测试
go test ./internal/config
```

### 依赖管理
```shell
# 整理依赖
just tidy

# 其他 Go mod 命令
go mod download
go mod verify
```

## 架构

### 项目结构
- `main.go` - 入口，调用 `cmd.Execute()`
- `cmd/` - Cobra 命令定义
  - `root.go` - 根命令、全局 flag（`-D` / `-o` / `-R`）、`registerCommands`
  - `status.go` / `visibility.go` / `pages.go` / `topics.go` / `doctor.go` - 五个仓库级命令（Website 读写合并进 `pages`）
- `internal/repo/` - origin 解析（scp-like / https / ssh://，含 Enterprise host）
- `internal/ghapi/` - 唯一 shell out 到 `gh` 的地方：`JSON` / `Mutate` / `Exec`、dry-run、404→`ErrNotFound`
- `internal/ui/` - 表格与 JSON 渲染
- `internal/config/` - 基于 Viper 的配置初始化，`assets/strings.yml` 通过 go:embed 打包
- `dist/` - 编译产物输出目录
- `justfile` - 任务运行器（构建、运行、上传等）
- `package.json` - 仅保留 husky 的 npm 生命周期钩子
- `llms.txt` - 给本地 AI 工具的项目速览（命令面、架构、硬规则）

### 关键组件

**CLI 框架**：Cobra 管命令结构，Viper 管文案配置

**构建系统**：justfile 作为任务运行器执行 Go 命令，支持交叉编译

**配置系统**：
- 通过 Viper 从 `internal/config/assets/strings.yml` 加载配置（go:embed）
- 使用 `InitConfig()` 读取，`init()` 里重建 rootCmd 以让子命令 Short 文案生效
- 在命令实现中通过 `viper.GetString()` 访问配置值

**ghx 契约（改代码前必须遵守）**：
- 幂等：目标状态等于当前状态时打印 `already ...` 并退出 0，不发请求
- `-D` 酷跑：只打印请求，零网络
- `404` 即未开启：`GET .../pages` 与 `.../actions/permissions` 的 404 视为 disabled
- Pages 来源切换：`pages enable` 显式传 `-b` / `-p` / `-t` 时用 `PATCH .../pages` 收敛；不带参数时已开启即 noop
- visibility 必须走 `gh repo edit ... --accept-visibility-change-consequences`
- 退出码：0 成功/已是目标状态，1 参数错误，2 gh 或 API 失败
- 不做批量、不做 `ghx.yaml` 声明式收敛

**命令结构**：
- 根命令定义在 `cmd/root.go`，`registerCommands` 集中注册
- 版本号通过 ldflags 注入（变量声明保持 `var version = "x.y.z"`，供 vstamp 改写）
- 欢迎消息和应用描述从配置加载

### 新增命令
1. 在 `cmd/` 目录使用 Cobra CLI 创建新命令文件：
   ```shell
   cobra-cli add <command-name>
   ```
2. 命令会自动注册到根命令
3. 在命令实现中使用 Viper 访问配置
4. 子命令，都可以加一个 `Aliases: []string{"xx"}` 的短名
5. 关于 flag：凡是定义 flag，都必须通过 `StringP` / `BoolP` / `IntP` 等 `P` 系列方法配置简写短名（如 `-p` / `--pretty`），不要使用无短名的 `String` / `Bool` / `Int`
6. 有更新之后，同步更新 `README.md/llms.txt`
7. 如果有初始化 `init` 命令，template 优先使用文件， 通过 `//go:embed` 打进二进制里
8. `docs/` 下的文档按 `NNN-标题.md` 三位数字编号命名（如 `001-weiyun-upload-protocol.md`、`002-command-examples.md`），新文档沿用下一个可用编号；`docs/superpowers/` 下的文档沿用 superpowers 自身规则

### 配置
- 配置文件使用 YAML 格式
- 应用字符串、欢迎消息和描述存储在 `strings.yml`
- 导入 `config` 包时自动完成配置初始化
- cli的配置文件第一选择是 `~/.config/cli/config.yml` 这个位置/命名


### 测试策略
- 个人工具，从简：只写表达式生成的表驱动测试（这是最容易出错的纯逻辑），其余模块靠手动 dry-run 验证，不追求覆盖率。
