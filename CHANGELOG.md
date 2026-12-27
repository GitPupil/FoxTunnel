# FoxTunnel · Changelog

## [v2.6.2](https://github.com/GitPupil/FoxTunnel/releases/tag/v2.6.2) · 正式版 / Stable

### 简体中文

- Windows 程序和快捷方式、Mac 应用、托盘、设置页、监控页和浏览器标签页统一使用狐狸图标。托盘灰色表示关闭，橙色表示连接中、检测中或部分可用，绿色表示就绪，红色表示连接失败或恢复异常。
- 首次识别出与已保存端口匹配的旧版 AliyunTray 托管配置时，先备份再迁移，保留原有自动或手动模式及旧 PAC。自定义或冲突文件不自动覆盖。迁移后请完全退出并重新打开 Firefox。
- 修复旧版配置和 PAC 换行差异导致的诊断误报。隐私面板保存成功后自动收起，第三方出口 IP 查询仍默认关闭。
- 更新中英文截图、操作演示及跨平台图标生成、安装与验证流程。

### English

- The Windows executable and its shortcuts, Mac app, tray, settings, monitor and browser tabs now share the fox logo. Gray means off, amber means connecting, checking or partially available, green means ready, and red indicates a connection or restoration failure.
- FoxTunnel backs up matching AliyunTray profiles before migrating them. It preserves the saved port, automatic or manual mode and legacy PAC. Custom or conflicting files are left alone. Quit and reopen Firefox after migration.
- Fixed false diagnostic warnings for recognized legacy profiles and PAC line endings. The privacy panel collapses after a successful save. Third-party exit IP checks remain off by default.
- Refreshed bilingual screenshots and demos. Builds now generate and check native icons and verify packaged resources.

## [v2.6.1](https://github.com/GitPupil/FoxTunnel/releases/tag/v2.6.1) · 正式版 / Stable

### 简体中文

- 在访问文件系统前检查 SSH 私钥路径，拒绝父目录跳转、UNC 共享、Windows 设备路径和可能被 SSH 展开的特殊标记。增加中文及带空格路径的回归测试。
- 升级时请先退出旧版，再解压对应平台的 ZIP。原有配置和隐私偏好会保留。如果旧路径不再适用，请重新选择本机普通文件，使用绝对路径或 `~/.ssh/…`，避免 `..`、`%` 和 `${…}`。
- 自动化测试使用的 Playwright 从 1.56.0 升至 1.66.1。客户端无需安装 Playwright。新增 CodeQL、依赖扫描和多隧道恢复测试，并更新双语主页、演示和常见问题。

### English

- Validate SSH private key paths before filesystem access. Reject parent traversal, UNC shares, Windows device paths and tokens that SSH may expand. Regression tests cover Chinese characters and spaces.
- Quit the old app and extract the ZIP for your platform. Existing settings and privacy preferences carry over. If a saved path is rejected, select a regular local file using an absolute path or `~/.ssh/…`. Avoid `..`, `%` and `${…}`.
- Updated Playwright from 1.56.0 to 1.66.1 for automated tests only. Added CodeQL, dependency scanning and multi-tunnel recovery tests, plus bilingual demos and FAQs.

## [v2.6.0](https://github.com/GitPupil/FoxTunnel/releases/tag/v2.6.0) · 正式版 / Stable

### 简体中文

- 沿用 v2.6.0-rc.1 的应用功能。相比 v2.4.0，新增 SSH 连接向导、主机指纹核对、多服务器管理、本机诊断及端口修复。
- 首次使用提供中英文隐私政策和联网说明。第三方出口 IP 查询默认关闭，可选仅手动或自动及手动。关闭查询时不核对预期出口。
- Firefox 可选择禁止直连回退。仅覆盖所选配置中遵循代理规则的网页请求，保留本机回环访问。保存后完全重启 Firefox。

### English

- Promotes the v2.6.0-rc.1 feature set. Since v2.4.0, FoxTunnel adds guided SSH setup, host fingerprint verification, multiple saved servers, local diagnostics and port repair.
- The bilingual first-run notice explains privacy and network requests. Third-party exit IP checks default to off, with manual and automatic options. No expected IP comparison occurs while checks are off.
- Firefox can block direct fallback for web requests following the selected profile’s proxy rules. Loopback stays available. Fully restart Firefox after saving.

## [v2.6.0-rc.1](https://github.com/GitPupil/FoxTunnel/releases/tag/v2.6.0-rc.1) · 预发布版 / Prerelease

- 新增中英文隐私政策、首次使用告知和网络请求说明。第三方出口查询默认关闭，可选仅手动或自动及手动。Firefox 新增禁止直连回退选项。
- Added a bilingual privacy policy, first-run notice and network disclosures. Exit checks default to off, with manual and automatic options. Firefox can now block direct fallback.

## v2.5.0-rc.3 · 本地候选版 / Local candidate

- 支持多台服务器的新增、编辑、重命名、选择和删除。保留原连接配置，共用本机端口。切换前请关闭代理。
- Manage multiple saved servers with a shared local port. Existing settings load automatically. Stop the proxy before switching.

## v2.5.0-rc.2 · 本地候选版 / Local candidate

- 支持会话密码登录、缺失组件检测、自动选择本机端口和修复已托管的 Firefox 配置。
- Adds session-only password login, dependency checks, automatic local port selection and repair of managed Firefox files.

## v2.5.0-rc.1 · 本地候选版 / Local candidate

- 首次使用向导、私钥文件选择器、SSH 登录与本机 SOCKS5 测试，以及首次连接主机指纹确认。
- First-run wizard, native private key picker, SSH login and local SOCKS5 test, and confirmation of new host fingerprints.

## v2.4.0 · 正式版 / Stable

- 支持中英文即时切换和语言偏好保存。新增双平台界面回归测试、示例截图与故障排查说明。FoxTunnel 禁用 SSH 的 LocalCommand，依赖此选项的用户请先检查 SSH 配置。
- Switch languages without restarting and keep your preference. Includes desktop regression tests, example screenshots and troubleshooting. Review any SSH setup that depends on LocalCommand, which FoxTunnel now disables.

## v2.4.0-rc.2 · 转发测试修复 / Forwarding test fix

- `TestForward` 在第二条连接传输一个字节后才关闭连接池，避免拨号尚未完成时误报。新增对失败隧道计数的检查。代理运行逻辑保持不变。
- `TestForward` now waits for a byte on the second connection before shutting down the pool. It checks counters on both the working and failed tunnels. Runtime behavior is unchanged.

## v2.4.0-rc.1 · 双语界面候选版 / Bilingual interface release candidate

- 界面语言可跟随系统或手动选择简体中文、英文。切换时保留连接和未保存的表单内容。
- Switch between Simplified Chinese, English and the system default without restarting or discarding form edits.

## v2.3.0-rc.2 · 双语免责声明 / Bilingual disclaimer

- 在中英文说明、设置页及两个平台的压缩包中加入双语免责声明，保留 MIT 许可证。
- Added a bilingual disclaimer to both guides, the settings page and both platform archives. The MIT License remains unchanged.

## v2.3.0-rc.1 · 拥塞控制候选版 / Congestion control release candidate

- 在托盘和设置页选择跟随服务器、CUBIC 或 BBR。指定算法会校验每条隧道，建连后恢复服务器默认值。
- Switch between server default, CUBIC and BBR. Explicit modes verify each tunnel and restore the server default after setup.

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
