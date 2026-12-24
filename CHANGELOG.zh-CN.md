# 更新日志

[English](CHANGELOG.md)

按版本记录主要改动。日期为发布日期（UTC+8）。下载文件和验证说明见 [GitHub Releases](https://github.com/sihuangtech/probelune-dashboard/releases)。

## [0.1.3] - 2026-12-25

### 变更

- 容器网页构建环境升级到 Node.js 26.15.0（原为 26.13.1）。
- 容器服务端编译环境升级到 Go 1.27.5（原为 1.27.3）。
- 容器运行环境升级到 Alpine 3.25.1（原为 3.24.4）。
- 更新网页依赖，包括 Vue 3.5.48、Element Plus 2.14.10、Vue Router 5.7.7、Vue I18n 11.6.0 和 Vite 8.4.6。
- 更新服务端模块，包括 `golang.org/x/crypto` 0.62.0、`golang.org/x/oauth2` 0.38.0 和 `modernc.org/sqlite` 1.64.0。

### 安全

- 更新网页依赖后，`npm audit` 报告的漏洞已全部消除，其中包括 Vite 开发服务器的一个严重漏洞。

## [0.1.2] - 2026-11-24

### 新增

- 可选的只读演示，使用独立数据库和示例数据，由 `PROBELUNE_DEMO_MODE` 开启，入口在登录页。
- 中英文隐私政策，无需登录即可查看。

### 变更

- 网页、桌面和移动端会话从登录起有效 180 天。此前移动端和配对会话为 30 天，其他会话为 8 小时。已有会话保持原来的到期时间。
- 构建时从网页包信息读取版本号，并通过 `/healthz` 返回。
- 容器镜像使用 Node.js 26.13.1 和 Alpine 3.24.4。

### 修复

- 演示数据库初始化失败的问题。

## [0.1.1] - 2026-11-03

v0.1.1 的源码快照于 2026-11-04 更新过。

### 新增

- UDP 监测、按检测类型筛选，以及各协议的介绍。
- 监测列表、监测详情和公开状态页显示可用性色块，可设置回看范围和色块时长。缺测与检测失败分开显示。
- 通过注册面板执行器，从面板所在主机发起检测和诊断。
- 界面支持英语、简体中文、繁体中文、日语、韩语、德语、法语和西班牙语。
- 浅色、深色和跟随系统主题，并记住语言和主题选择。
- 监测列表新增独立的最新延迟列。

### 变更

- 总览按服务器汇总健康状态，与监测管理分开。
- 设置页分区显示，审计记录支持分页和多语言。
- 窄屏以卡片显示各目标结果；语言、主题和源码入口移到页面顶部。
- 协议依赖更新到 `v0.1.1`；容器网页构建使用 Node.js 26.13.0。

### 修复

- 响应式布局和结果标签的问题，以及深色主题对比度过低的问题。

## [0.1.0] - 2026-11-03

### 新增

- 自托管的 Vue 与 Go 面板，使用 SQLite 存储，提供按角色划分的权限和 v1 版本化 API。
- 多节点持续监测 HTTP/HTTPS、TCP、ICMP 和 DNS，并汇总历史数据。
- 故障事件、维护窗口和即时诊断。
- SMTP、带签名和重试的 Webhook，以及可选的自管 FCM 通知。
- 节点注册、客户端配对和会话管理。
- 公开状态页、Docker 与 systemd 部署，以及数据库和密钥的一致性备份。

[0.1.3]: https://github.com/sihuangtech/probelune-dashboard/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/sihuangtech/probelune-dashboard/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/sihuangtech/probelune-dashboard/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/sihuangtech/probelune-dashboard/releases/tag/v0.1.0
