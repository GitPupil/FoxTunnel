# FoxTunnel 隐私政策

适用于 Windows 和 macOS 的 FoxTunnel 2.6.2 正式版。维护者为 GitPupil。本文说明从本项目取得的客户端行为。第三方修改版、服务器运营者和浏览器有各自的数据处理方式。

## 本机数据

应用无需注册，没有内置广告、使用统计或崩溃上传。设置页和监控页仅监听本机回环地址，使用随机链接，分别在 10 分钟和 2 小时后失效。浏览器可能保留访问历史。请勿分享链接、真实设置截图或未脱敏的错误信息。

Windows 使用 %APPDATA%\FoxTunnel，Mac 使用 ~/Library/Application Support/FoxTunnel。connection.json 保存服务器名称、地址、用户名、端口、密钥路径、认证方式、预期出口和隧道选项。language.txt 保存语言，privacy.json 保存告知版本、出口查询选择及本地修订标识。这些文件没有应用层加密。请保护操作系统账户和备份。删除服务器配置不会删除密钥或 SSH 信任记录。

私钥由系统 SSH 客户端使用。密码仅在系统弹窗输入，供一次测试或本次代理会话的隧道使用，结束时释放。FoxTunnel 不把密码或私钥内容写入配置，不向维护者发送凭据。仅把密码用于可信的目标服务器。确认主机公钥会更新 ~/.ssh/known_hosts。浏览器配置变更会写入所选 Firefox 配置目录的 user.js，自动切换还会写入 FoxTunnel.pac。

启动时，程序只自动迁移与已保存端口匹配的旧版托管配置。备份保存在本机 FoxTunnel 配置目录的 Backups/Firefox-* 下，可能包含本机配置路径。请勿公开，确认迁移成功后可自行删除备份。

## 网络请求与接收方

测试或启动时，系统 SSH 会连接指定服务器。确认新主机可能使用 ssh-keyscan。服务器可看到连接来源、账号、目标地址及流量特征，并可读取未端到端加密的内容。密钥模式下的 SSH 配置可能涉及跳板机。DNS 解析、目标网站和浏览器自身的联网取决于你的配置。服务器及网站可能位于其他国家或地区。

第三方出口 IP 查询默认关闭。仅手动模式允许从菜单刷新或打开浏览器检测。自动模式还会在首条隧道上线、全部离线后恢复及重建连接时查询。刷新通过 SOCKS5 访问 https://api.ipify.org，失败时尝试 https://checkip.amazonaws.com/。浏览器检测只在点击后打开 https://checkip.amazonaws.com/，使用实际浏览器路由，可能直连。接收方可看到请求时的公网 IP、时间和请求头。它们自行决定日志留存和处理地点。FoxTunnel 不主动将服务器列表、用户名或私钥附加到查询中。

## 你的选择

在设置页的“隐私与使用须知”中保存选择，可随时关闭查询。关闭会取消仍在进行的应用内查询，不能撤回已发送的数据或关闭浏览器页面。关闭时不核对预期出口 IP。开启查询不代表出口不匹配时会阻止流量。

自动切换允许直连。禁止直连模式只为所选 Firefox 配置中遵循代理规则的新网页请求移除直连回退，保留本机回环访问。更改后需完全重启 Firefox。其他应用、浏览器自身的部分服务、DNS、WebRTC、扩展、已有连接和被修改的配置不在保证范围内。请自行核实实际网络路径。

## 保留、删除和联系

配置保留到更改或自行删除。监控统计和最近一次检测结果主要在当前进程内使用。退出应用可结束会话。卸载前备份所需数据，退出 Firefox，移除确认由 FoxTunnel 管理的 user.js 和 PAC 文件，重开 Firefox 并恢复网络设置。按需删除本机配置目录，单独管理 SSH 信任记录和浏览历史。旧版 AliyunTray 目录可能被再次读取。

隐私问题可通过 GitPupil/FoxTunnel 仓库联系维护者。没有私密渠道时请仅索取联系方式，不要提交实际地址、账号、密钥、密码或设置链接。请只在合法、获授权的环境中使用。

# FoxTunnel Privacy Policy

This notice covers FoxTunnel 2.6.2 for Windows and macOS maintained by GitPupil. Modified distributions, server operators and browsers have their own practices.

## Local data

No account is required. The app includes no ads, usage analytics or crash uploads. Settings and monitor pages use random loopback URLs expiring after 10 minutes and two hours respectively. Browser history may retain URLs. Keep links, real screenshots and raw errors private.

Windows stores files under %APPDATA%\FoxTunnel and Mac under ~/Library/Application Support/FoxTunnel. connection.json contains server names, addresses, usernames, ports, key paths, authentication methods, expected IPs and tunnel options. language.txt stores language. privacy.json holds the notice version, exit check preference and local revision identifier. These files have no application-level encryption. Protect your OS account and backups. Removing a server keeps its key files and SSH trust records.

The system SSH client uses private keys. Enter passwords only in the system dialog for trusted servers. Passwords are used for a test or the current proxy session and released at the end. FoxTunnel does not store passwords or private key contents in configuration or send credentials to the maintainer. Host confirmation updates ~/.ssh/known_hosts. Browser changes write user.js in the chosen Firefox profile. Automatic switching also writes FoxTunnel.pac.

At startup, only recognized legacy profiles matching the saved port are automatically migrated. Backups under Backups/Firefox-* in the local FoxTunnel configuration directory may contain local profile paths. Keep them private and delete them if desired after verifying the migration.

## Requests and recipients

Testing or starting a connection contacts your SSH server. New host verification may use ssh-keyscan. The server can see the connection source, account, destinations, traffic patterns and content lacking end-to-end encryption. SSH settings in key mode can involve jump hosts. DNS, websites and the browser may make other requests depending on configuration. Servers and sites can be in other countries.

Third-party IP checks are off by default. Manual mode permits menu refresh and browser checks. Automatic mode also checks when the first tunnel connects, all tunnels recover from being offline or the pool restarts. Refresh uses SOCKS5 to contact https://api.ipify.org and falls back to https://checkip.amazonaws.com/ on failure. The browser check opens https://checkip.amazonaws.com/ only on request and may connect directly. Recipients see the public IP used, time and request headers. They determine their own processing locations and retention. FoxTunnel does not attach server lists, SSH usernames or keys to these requests.

## Your choices

Save your preference under Privacy & acceptable use. Turning checks off cancels pending in-app checks. It cannot recall data already sent or close browser tabs. Off disables expected IP comparisons. A mismatch only warns.

Automatic switching permits direct traffic. Block direct fallback removes the direct alternative for new web requests following proxy rules in the selected Firefox profile. Loopback remains available. Fully restart Firefox after changing modes. This does not guarantee coverage of other apps, browser services, DNS, WebRTC, extensions, existing connections or modified settings. Verify your route independently.

## Retention, removal and contact

Settings persist until changed or deleted. Monitoring data and the latest check result are used within the running process. Quit to end the session. Back up needed data, exit Firefox, remove only managed user.js and PAC files, reopen Firefox and restore network settings. Delete local configuration as needed. Manage SSH trust records and browser history separately. A legacy AliyunTray folder may be read again.

Contact GitPupil through the GitPupil/FoxTunnel repository. If private reporting is unavailable, request a private contact without sharing real addresses, accounts, keys, passwords or settings URLs. Use only for lawful, authorized purposes.
