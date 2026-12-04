---
pageType: home
title: 'ghx'
titleSuffix: '一行命令，幂等设置 GitHub 仓库'

hero:
  name: 'ghx'
  text: 让仓库设置可以被重复执行
  tagline: 基于 gh 的 Go CLI：幂等、可预览、可读回
  actions:
    - theme: brand
      text: 快速开始
      link: /guide/getting-started
    - theme: alt
      text: 命令参考
      link: /guide/commands

features:
  - title: 幂等
    details: 已经是目标状态时输出 already 并退出 0，不发任何请求。
    icon: ♻️
  - title: 可预览
    details: -D / --dry-run 只打印将要发送的请求，零网络调用。
    icon: 🔍
  - title: 可读回
    details: status 汇总可见性、Pages、Actions、默认分支与 topics。
    icon: 📊
  - title: 构建在 gh 之上
    details: 复用本机 gh 的认证与权限，不另存 token。
    icon: 🔑
---
