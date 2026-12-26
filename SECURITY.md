# 安全与隐私 · Security and privacy

**自动模式允许直连。** Firefox 使用 `SOCKS5 127.0.0.1:端口; DIRECT`。隧道未启动、异常断开、代理不可达时，网站可能看到本地公网 IP。已打开的长连接也可能继续沿用原来的网络路径。需要强制禁止直连的场景请勿依赖此模式。

- 仅使用你有权访问的 SSH 服务器。建议使用独立的普通账户、每台设备单独的密钥，并从可信渠道核对服务器主机指纹。程序启用严格的主机密钥检查。密钥登录使用非交互认证。
- 密码模式使用系统弹窗，测试连接和实际启动时分别输入。仅在核对目标地址后输入。密码仅随当前会话保留，关闭代理后丢弃。配置文件仅记录登录方式。不要在网页或私钥路径栏填写密码。
- 本机 SOCKS5 端口无需密码。共享电脑上的其他本机进程可能使用它。保持端口专用，避免隧道关闭时其他程序接管端口。设置页使用临时回环端口和随机路径，十分钟后失效。
- 连接文件含当前及备用服务器的主机、用户名、预期出口 IP 和密钥路径。请勿分享配置文件、设置页链接、私钥、未脱敏日志或真实设置截图。
- [第三方查询](PRIVACY.md)默认关闭。仅手动模式允许主动查询，自动模式还会在连接与重连时查询。刷新时，程序通过代理向 api.ipify.org 查询公网 IP，失败时尝试 checkip.amazonaws.com。浏览器检测会打开 checkip.amazonaws.com，该服务将看到本次访问的出口地址。预期 IP 不符只会提示，不会阻断请求。
- 如发现安全问题，请优先使用[GitHub 私密漏洞报告入口](https://github.com/GitPupil/FoxTunnel/security/advisories/new)。若入口不可用，请仅公开请求私密联系方式，避免发布敏感细节。

### 运行与维护

- FoxTunnel 在所有 SSH 会话中禁用 `LocalCommand`。仍会读取本机 SSH 配置，包括跳板机及 `ProxyCommand` 等设置。仅使用可信配置。不要把私钥内容粘贴到设置页。
- 默认拥塞模式无需更改服务器。指定 BBR 或 CUBIC 会临时影响服务器的新连接，异常终止后请核对原值。只在自己管理且允许变更的服务器上使用。
- 发现异常时先停止敏感浏览活动，退出 FoxTunnel，核对 Firefox 配置、端口和服务器登录记录。如怀疑私钥泄露，请从服务器撤销对应公钥并更换密钥。反馈问题时仅提供版本、平台和脱敏后的错误信息。

## English

**Automatic mode can fall back to a direct connection.** Sites may see your normal public IP if SSH stops or the proxy becomes unreachable. Existing connections may keep their original route. Do not rely on automatic mode when direct traffic must be blocked.

Use an authorized server and a dedicated unprivileged account. Verify the host fingerprint independently and use separate keys per device. FoxTunnel checks host keys strictly and uses noninteractive authentication for key logins. Password mode prompts separately for testing and starting a session. Check the destination in the system dialog. The password is discarded when the session ends. Only the login method is saved. Never enter a password on a web page or in the key field. Local processes can use the unauthenticated loopback SOCKS listener. Reserve the port exclusively for FoxTunnel.

Connection files include all saved servers. Keep connection files, settings URLs, screenshots with real values, private keys and raw logs private. Settings use a random loopback URL that expires after ten minutes. [Third-party checks](PRIVACY.md) default to off. Manual mode allows explicit checks. Automatic mode also checks on connection and reconnection. On refresh, FoxTunnel checks api.ipify.org through SOCKS and falls back to checkip.amazonaws.com. The browser check opens checkip.amazonaws.com and exposes the current route's public IP to that service. An IP mismatch only triggers a warning.

Use [private vulnerability reporting](https://github.com/GitPupil/FoxTunnel/security/advisories/new). Otherwise request a private contact without disclosing sensitive details in a public issue.

### Operations

- FoxTunnel disables SSH `LocalCommand` in every session. SSH still reads local settings such as jump hosts and `ProxyCommand`. Use only trusted configuration. Never paste private key material into Settings.
- Server default leaves the host unchanged. BBR and CUBIC can temporarily affect new connections across the host. Use them only on servers you administer with approval. Check the original setting after an abnormal exit.
- If something looks wrong, stop sensitive browsing, quit FoxTunnel and review Firefox settings, local ports and server sign-ins. Revoke the corresponding public key and rotate credentials if you suspect key exposure. Share only version, platform and redacted errors in reports.
