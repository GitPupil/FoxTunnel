# FoxTunnel

**从 Windows 托盘或 Mac 菜单栏开关 SSH 代理，让 Firefox 自动跟随。**

[English](README.en.md) · [安全与隐私](SECURITY.md) · [版本记录](CHANGELOG.md) · [MIT 许可证](LICENSE)

FoxTunnel 使用系统 OpenSSH 在本机建立 SOCKS5 隧道。它可以单独配置一个 Firefox 用户配置文件，无需安装浏览器扩展，也不改系统代理。程序由你手动启动，平时打开程序不会自动连接。

> **自动模式允许直连。** 如果代理关闭或 SSH 意外中断，Firefox 可能改用本地网络，网站会看到当前网络的公网 IP。出口 IP 不匹配只触发提示。需要阻止直连时请勿依赖自动模式。

## 选择版本

| 平台 | 文件 | 验证状态 |
| --- | --- | --- |
| Windows x64 | `FoxTunnel-Windows-x64.zip` | Windows 环境构建和测试 |
| macOS 13+，Intel 和 Apple Silicon | `FoxTunnel-macOS-Universal.zip` | 已交叉构建，待 Mac 实机验证 |

当前为 **v2.1.0-rc.1 候选版**。两个压缩包均未使用发行者证书签名，Mac 版未经过 Apple 公证，系统可能阻止启动。请从可信渠道获取程序，核对 `FoxTunnel-SHA256SUMS.txt` 中对应文件的 SHA-256。

## 第一次使用

1. 准备一台允许 SSH 动态端口转发的服务器。确认本机已安装 OpenSSH 客户端、curl 和 Firefox，先运行一次 Firefox 创建配置。建议使用专用普通账户。
2. 在终端用自己的地址和用户名测试 SSH 登录，例如 `ssh tunnel@ssh.example.com`。从可信渠道核对主机指纹，确保密钥或 SSH 代理能完成非交互认证。程序不会要求输入服务器密码。
3. 解压后，Windows 运行 `FoxTunnel.exe`，Mac 将 `FoxTunnel.app` 拖入“应用程序”再打开。新用户会看到本机设置页。已有配置时，从菜单打开 **连接与 Firefox 设置**。
4. 填写服务器地址或 SSH 别名。用户名、SSH 端口和私钥路径留空可沿用 SSH 配置。只填写密钥文件路径，不粘贴密钥内容。本机 SOCKS5 端口默认是 `1080`。
5. 在“浏览器配置”选择要使用的 Firefox 配置。将“保存时执行”改为 **开启自动切换**，点击 **保存设置**。完全退出 Firefox 并重开一次。以后切换无需重启。
6. 点击托盘或菜单栏里的 **开启代理**。选择 **用 Firefox 查看实际出口**，对照服务器公网 IP。关闭代理后刷新同一页面，应看到本地网络出口。已有长连接可能需要重新建立。

![FoxTunnel 本机连接与 Firefox 设置页，使用示例地址](docs/images/settings.png)

图中的域名、用户名和 IP 是示例值。“保持现状”会保留已有浏览器设置。设置页十分钟后失效，可以从菜单重新打开。

## 日常操作

| 菜单 | 功能 |
| --- | --- |
| 开启代理 / 关闭代理 | 启动或结束当前程序管理的 SSH 隧道 |
| 刷新出口 IP | 通过 SOCKS5 检测代理出口和检测时间 |
| 用 Firefox 查看实际出口 | 在浏览器中检查新请求使用的网络 |
| 连接与 Firefox 设置 | 查看连接错误，修改连接前先关闭代理 |
| 退出并关闭代理 | 关闭隧道并退出，无开机启动项 |

绿色表示已测得符合设置的出口，橙色表示连接中、检测中或异常，灰色表示已关闭。若开启失败，检查 SSH 登录、主机指纹和端口占用。程序另用回环端口 `47183` 防止重复启动。手动代理模式下关闭隧道后 Firefox 可能无法联网。

## 升级和移除

- 先退出旧版。若没有 FoxTunnel 配置，程序会尝试读取旧版 AliyunTray 的连接参数。首次保存时写到新目录，保留原文件。不要同时运行两个版本。
- Windows 配置为 `%APPDATA%\FoxTunnel\connection.json`，Mac 为 `~/Library/Application Support/FoxTunnel/connection.json`。
- 选择自动切换后，程序在所选 Firefox 配置目录管理 `user.js` 和 `FoxTunnel.pac`。遇到其他来源的 `user.js` 会拒绝覆盖。可通过 Firefox 的 `about:profiles` 找到对应的根目录。
- 卸载时完全退出程序和 Firefox。先备份，再移走确认由本程序生成的 `user.js` 和 PAC 文件，旧版可能名为 `AliyunTray.pac`。重开浏览器并在网络设置恢复原代理选项。随后按需删除应用和本机配置目录。

## 从源码构建

使用 Windows 或 macOS、go.mod 指定的 Go 工具链和 Python 3.10+。在仓库根目录执行以下命令。

```sh
go mod download
go mod verify
go vet ./...
go test ./...
python package.py
```

如系统使用 `python3`，请替换命令名。脚本在 `dist/` 生成两个平台的 ZIP 和校验文件。可选运行 `python test_switch.py`，在独立的临时 Firefox 配置和回环测试服务中验证切换。可通过环境变量 `FIREFOX_BIN` 指定浏览器路径。常规单元测试不需要 SSH 账户。

项目代码采用 MIT 许可证。分发包在 `licenses/` 保留 Go、purego 和 systray 的许可文本。FoxTunnel 是独立项目，与 Mozilla 或云服务商无隶属关系。
