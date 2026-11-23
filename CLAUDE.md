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
  - `root.go` - 根命令，包含 CLI 初始化
- `internal/config/` - 配置管理
  - `config.go` - 基于 Viper 的配置初始化
- `internal/assets/` - 配置文件
  - `strings.yml` - 应用字符串与消息
- `dist/` - 编译产物输出目录
- `justfile` - 任务运行器（构建、运行、上传等）
- `package.json` - 仅保留 husky 的 npm 生命周期钩子

### 关键组件

**CLI 框架**：使用 Cobra 管理命令结构，Viper 管理配置

**构建系统**：使用 NPM 脚本作为任务运行器执行 Go 命令，支持交叉编译

**配置系统**：
- 通过 Viper 从 `internal/assets/strings.yml` 加载配置
- 使用 `InitConfig()` 设置配置路径并读取
- 在命令实现中通过 `viper.GetString()` 等方法访问配置值

**命令结构**：
- 根命令定义在 `cmd/root.go`
- 版本号硬编码为 "1.0.0"（根命令中）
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
