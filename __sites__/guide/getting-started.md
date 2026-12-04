# 快速开始

ghx 是 `gh` 的补充：把常见的仓库设置包装成**可重复执行**的命令。它不保存 token，所有调用都通过本机 `gh` 完成。

## 前置条件

- [GitHub CLI](https://cli.github.com/) 已安装并登录：`gh auth login`
- Go 1.27+、[just](https://github.com/casey/just)（用于构建与运行）

先检查环境：

```sh
just start doctor
```

## 安装

从源码构建并软链到 `/usr/local/bin`：

```sh
just install
```

也可以只构建当前平台二进制：

```sh
just macos-build
./dist/ghx --help
```

## 第一条命令

在任意 Git 仓库目录中运行，ghx 会从 `origin` 解析出 `owner/repo`：

```sh
ghx status
ghx status -o json
```

输出包含：仓库、可见性、默认分支、Pages 状态与 URL、Website、Actions 状态、topics。

指定其他仓库：

```sh
ghx status -R aric-go/ghx
```

## 一个完整例子

把仓库设为 public、开启 Pages、再把 Website 指向 Pages 地址：

```sh
ghx visibility public -D        # 先预览
ghx visibility public           # 真正执行
ghx pages enable -t workflow -D
ghx pages enable -t workflow
ghx home pages
```

每一步都可以重复执行；已经是目标状态时只会输出 `already ...`。
