# FoxTunnel 路线图 · Roadmap

[简体中文主页](README.md) · [English home](README.en.md) · [Issues](https://github.com/GitPupil/FoxTunnel/issues)

## 简体中文

**当前版本** · [v2.6.2](https://github.com/GitPupil/FoxTunnel/releases/tag/v2.6.2) 支持 Windows 和 macOS，提供 SSH 连接向导、多服务器配置、负载均衡、Firefox 代理切换和双语隐私设置。

**持续维护**

- 用临时 SSH 服务器检查登录、并发转发、断线重连、连接计数与资源回收。
- 检查 CodeQL 和依赖告警。验证 Windows、Mac Intel 和 Apple Silicon 的构建及升级路径。
- 保持用户主动启动、第三方出口查询默认关闭、凭据不写入连接配置。

**候选方向** · 以下功能尚未发布，顺序和时间会随反馈调整。

| 方向 | 交付目标 |
| --- | --- |
| 版本与更新 | 展示当前版本，仅在用户主动选择时联网检查更新 |
| 导入 SSH 配置 | 预览主机别名和冲突项，经确认后导入，不复制私钥 |
| 连接诊断 | 区分登录、转发、网络延迟和出口核对结果 |
| 运维支持 | 脱敏诊断报告可在本机预览，由用户决定是否分享 |

请通过[功能建议](https://github.com/GitPupil/FoxTunnel/issues/new/choose)描述使用场景和期望的结果。安全问题请[私密报告](https://github.com/GitPupil/FoxTunnel/security/advisories/new)。

## English

**Current release** · [v2.6.2](https://github.com/GitPupil/FoxTunnel/releases/tag/v2.6.2) supports Windows and macOS with guided SSH setup, multiple server profiles, load balancing, Firefox proxy switching and bilingual privacy controls.

**Ongoing maintenance**

- Check authentication, parallel transfers, reconnection, connection counts and cleanup against disposable SSH servers.
- Review CodeQL and dependency alerts. Check builds and upgrade paths for Windows, Intel Macs and Apple Silicon.
- Preserve manual startup, optional third-party IP checks that default to off, and connection settings free of passwords and private key contents.

**Under consideration** · These features have no committed dates. Priorities depend on feedback.

| Area | Goal |
| --- | --- |
| Versions and updates | Display the installed version and check online only on request |
| SSH configuration import | Preview aliases and conflicts before importing, without copying private keys |
| Diagnostics | Distinguish authentication, forwarding, latency and exit IP checks |
| Support | Preview redacted diagnostics locally before deciding whether to share |

[Suggest a feature](https://github.com/GitPupil/FoxTunnel/issues/new/choose) with the use case and desired outcome. [Report vulnerabilities privately](https://github.com/GitPupil/FoxTunnel/security/advisories/new).
