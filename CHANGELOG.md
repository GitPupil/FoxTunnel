# FoxTunnel · Changelog

## v2.2.0-rc.1 · 多隧道候选版 / Multi-tunnel release candidate

- 保留单一 SOCKS5 入口，按近期速度、建连耗时和连接负载将新连接分配给 1～16 条独立 SSH 隧道。支持断线重连和实时监控。旧配置默认使用 1 条。
- One SOCKS5 listener balances connections across up to 16 independent SSH tunnels. Adaptive routing uses observed speeds, setup latency and active load. Added automatic reconnect and a live dashboard. Legacy settings default to one tunnel.

## v2.1.0-rc.1 · 本地候选版 / Local release candidate

- 使用 FoxTunnel 名称，更新设置页、托盘菜单和应用包。保留旧版连接和 Firefox 配置的读取能力。
- 增加中英文说明、示例截图、隐私说明、MIT 许可证和 Windows/macOS 自动构建检查。
- 默认手动启动。Firefox 自动模式在隧道不可用时允许直连。
- Windows 版和 Mac 通用版均未使用发行者证书签名。Mac 版仍待实机验证。

This release candidate introduces the FoxTunnel name, a refreshed settings page, compatibility with legacy profiles, bilingual guides and local package checks. Automatic mode permits direct fallback. The Mac build awaits hardware testing. Neither package has a publisher signature.

## v2.0.0 · 跨平台基准 / Cross-platform baseline

Windows tray and macOS menu bar implementations, OpenSSH dynamic forwarding, exit IP checks and Firefox profile switching.
