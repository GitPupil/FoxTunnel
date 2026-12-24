# 阿里云代理 2.0

Windows x64 和 macOS 13 及以上（Apple Silicon、Intel）。不注册启动项或系统服务。完全退出后需要手动打开程序，正常启动时代理为关闭状态。

## 在新电脑上使用

1. Windows 解压后运行 AliyunTray.exe。Mac 解压后将 AliyunTray.app 拖到“应用程序”，双击打开。应用没有商业签名或 Apple 公证，系统策略可能阻止运行。
2. 先运行一次 Firefox 以创建浏览器配置。准备好系统 OpenSSH 和 curl。用自己的账户和密钥确认能通过 SSH 免密登录，在信任新服务器前核对主机指纹。新设备需单独授权公钥，程序不会安装密钥，也不会接受未知主机指纹。
3. 首次运行会打开本机设置页。以后点击任务栏托盘或 Mac 顶部的 SSH 菜单，选“连接与 Firefox 设置”。页面只监听本机，十分钟后过期。
4. 填写服务器域名、IP 或本机 SSH 别名。用户名和 SSH 端口可留空以沿用 SSH 配置。私钥只填路径，如 ~/.ssh/id_ed25519，可留空使用已有 SSH 配置或代理。预期出口 IP 可留空。程序不会保存密码。建议使用专用普通账户。
5. 保留本机 SOCKS5 端口 1080，选择正确的 Firefox 配置和“开启自动切换”，保存后完整退出并重开 Firefox 一次。以后无需重启。默认“保持现状”不会改动浏览器。
6. 选择“开启代理”。绿色代表通过代理测得出口，橙色表示连接中、检测中或异常，灰色表示已关闭。连接失败时打开设置页查看原因。更改连接参数前先关闭代理。

## 网络与退出

- “刷新出口 IP”通过 SOCKS5 请求 api.ipify.org 或 checkip.amazonaws.com。“用 Firefox 查看实际出口”在 Firefox 新标签页打开 checkip.amazonaws.com。前者只检查隧道，后者显示浏览器这次请求的出口。
- 自动模式使用 Firefox PAC。代理关闭、SSH 掉线或代理不可达时可能直连并显示本地 IP。请勿让其他程序占用相同端口。切换后请刷新网页，长连接可能需要重新打开。
- “关闭代理”保留托盘。“退出并关闭代理”同时退出应用。手动代理模式下关闭隧道不会自动直连。应用不修改其他浏览器或操作系统的代理设置。
- 系统配置文件位于 Windows 的 %APPDATA%\AliyunTray\connection.json 和 Mac 的 ~/Library/Application Support/AliyunTray/connection.json。Firefox 配置目录内仅管理本程序创建的 user.js 和 AliyunTray.pac。若已有其他 user.js，程序会拒绝覆盖。
- 如需移除：退出应用和 Firefox，确认 user.js 首行标有 Managed by AliyunTray 后移走该文件及 AliyunTray.pac。重启 Firefox，在连接设置中恢复原来的代理选项。
