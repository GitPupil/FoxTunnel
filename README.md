# FoxTunnel

**从 Windows 托盘或 Mac 菜单栏开关 SSH 代理，让 Firefox 自动跟随。**

[English](README.en.md) · [安全与隐私](SECURITY.md) · [版本记录](CHANGELOG.md) · [MIT 许可证](LICENSE)

FoxTunnel 使用系统 OpenSSH 在本机建立 SOCKS5 隧道。它可以单独配置一个 Firefox 用户配置文件，无需安装浏览器扩展，也不改系统代理。程序由你手动启动，平时打开程序不会自动连接。

> **免责声明与使用规范** · 仅限科研、教学、网络测试、远程办公等合法且获授权的用途。请遵守适用法律法规和服务条款，不得非法绕过访问限制、未经授权访问系统或侵犯他人权益。
>
> 软件按现状提供，不保证匿名性或服务连续性。使用前请阅读[完整声明](DISCLAIMER.md)。本声明不增加或修改 [MIT 许可证](LICENSE) 的授权条件。

> **自动模式允许直连。** 如果代理关闭或 SSH 意外中断，Firefox 可能改用本地网络，网站会看到当前网络的公网 IP。出口 IP 不匹配只触发提示。需要阻止直连时请勿依赖自动模式。

## v2.3.0-rc.2 候选版

本版在设置页和安装包中加入中英文免责声明。请使用本版随附的 [FoxTunnel-SHA256SUMS.txt](https://github.com/GitPupil/FoxTunnel/releases/download/v2.3.0-rc.2/FoxTunnel-SHA256SUMS.txt) 校验压缩包。

[发布说明](https://github.com/GitPupil/FoxTunnel/releases/tag/v2.3.0-rc.2) · 此仓库为私有仓库，下载前请登录有访问权限的 GitHub 账号。

| 平台 | 安装包 | 验证状态 |
| --- | --- | --- |
| Windows x64 | [FoxTunnel-Windows-x64.zip](https://github.com/GitPupil/FoxTunnel/releases/download/v2.3.0-rc.2/FoxTunnel-Windows-x64.zip) | 已在 Windows 测试 |
| macOS 13+，Intel 和 Apple Silicon | [FoxTunnel-macOS-Universal.zip](https://github.com/GitPupil/FoxTunnel/releases/download/v2.3.0-rc.2/FoxTunnel-macOS-Universal.zip) | 已交叉构建，待 Mac 实机验证 |

两个应用均无发行者证书签名，Mac 版未经过 Apple 公证。解压前可在下载目录运行以下命令，将结果与上方校验文件中同名文件的值逐字比对。

- Windows PowerShell　`Get-FileHash .\FoxTunnel-Windows-x64.zip -Algorithm SHA256`
- macOS 终端　`shasum -a 256 FoxTunnel-macOS-Universal.zip`

### 从 v2.1 升级

退出旧版后再打开新版，原连接设置会保留。首次使用建议保留 **跟随服务器默认配置**，这个选项无需服务器管理权限。需要同时处理多条连接时，可先试 4 条隧道，点击托盘网速行查看各条隧道的负载。只有在你负责管理的 Linux 服务器上才考虑指定 BBR 或 CUBIC。

## 第一次使用

1. 准备一台允许 SSH 动态端口转发的服务器。确认本机已安装 OpenSSH 客户端、curl 和 Firefox，先运行一次 Firefox 创建配置。建议使用专用普通账户。
2. 在终端用自己的地址和用户名测试 SSH 登录，例如 `ssh tunnel@ssh.example.com`。从可信渠道核对主机指纹，确保密钥或 SSH 代理能完成非交互认证。程序不会要求输入服务器密码。
3. 解压后，Windows 运行 `FoxTunnel.exe`，Mac 将 `FoxTunnel.app` 拖入“应用程序”再打开。新用户会看到本机设置页。已有配置时，从菜单打开 **连接与 Firefox 设置**。
4. 填写服务器地址或 SSH 别名。用户名、SSH 端口和私钥路径留空可沿用 SSH 配置。只填写密钥文件路径，不粘贴密钥内容。本机 SOCKS5 端口默认是 `1080`。
5. 在“浏览器配置”选择要使用的 Firefox 配置。将“保存时执行”改为 **开启自动切换**，点击 **保存设置**。完全退出 Firefox 并重开一次。以后切换无需重启。
6. 点击托盘或菜单栏里的 **开启代理**。选择 **用 Firefox 查看实际出口**，对照服务器公网 IP。关闭代理后刷新同一页面，应看到本地网络出口。已有长连接可能需要重新建立。

![FoxTunnel 本机连接与 Firefox 设置页，使用示例地址](docs/images/settings.png)

图中的域名、用户名和 IP 是示例值。“保持现状”会保留已有浏览器设置。设置页十分钟后失效，可以从菜单重新打开。

## 多隧道负载均衡

先选 **关闭代理**，再点击托盘的模式行或 **连接与 Firefox 设置**。在“负载均衡模式”选标准（1 条）、均衡（4 条）、高速（8 条）或自定义数量（1～16 条）。保存后重新开启代理。原有配置默认 1 条。只改数量时保持 Firefox 设置不变，无需重启浏览器。

Firefox 始终连接同一个 SOCKS5 端口。每条隧道使用独立 SSH 进程和临时本机回环端口。新连接根据近期实际下载速度、SOCKS5 建连耗时和当前负载动态选择隧道。同等条件轮流使用，缺少近期样本时按中性权重处理。单个连接无法叠加带宽。服务器可能限制 SSH 连接数量，建议先试 4 条。

托盘显示可用数和设置数，例如 7/8 表示有 7 条可用。某条隧道退出后，其他隧道继续接收新请求，受影响的页面可能需要刷新。临时网络故障会触发自动重连，重试间隔从 2 秒逐步增加至 60 秒。认证失败、主机密钥验证失败等错误需检查配置。手动关闭或退出会取消重试。全部断开时，Firefox 自动模式可能直连。出口检测每次通过其中一条隧道进行。

## 服务器拥塞控制

在托盘选择 **跟随服务器默认配置**、**CUBIC** 或 **BBR**。原有配置默认跟随服务器，无需运行远端脚本。选择会保存在本机。代理关闭时选择不会启动代理。运行中切换会断开并重新建立全部隧道，正在传输的数据可能中断，Firefox 自动模式可能直连。也可以关闭代理后在设置页保存选择。

指定算法时，FoxTunnel 通过一条额外的 SSH 连接，在 Linux 服务器内存中运行 Python 3 脚本，需要 ss、读写 TCP 默认算法的权限，以及按需加载和卸载内核模块的权限。无需修改启动配置，不会自动提权。仅在你有权管理的服务器上使用。建连和重连期间的默认算法变更会影响同期其他新 TCP 连接。每条隧道核实服务器端实际算法后才可用，每批建连结束就恢复默认值，关闭时尝试卸载本次加载的模块，不强制卸载占用中的模块。

同一服务器一次只允许一个指定算法的管理会话。单条隧道掉线会重连。若控制连接中断，程序会停止代理并提示检查，确认后可手动重开。远端脚本遇到连接关闭或超时会尝试恢复，单次变更窗口限制为 35 秒。服务器进程被强制杀死等情况可能阻止清理。若有异常请查看设置页提示，核对服务器的 `sysctl net.ipv4.tcp_congestion_control`。

## 实时监控

点击托盘的 **↓ 下载 / ↑ 上传** 网速行，打开仅限本机的实时监控页。每秒显示总网速、活动连接数和各隧道的状态、上下行速率、建连耗时与重试次数。两小时后页面失效，可从菜单重新打开。程序不会保存监控历史、网址或视频内容。

速率按本机转发的字节统计，包含 SOCKS 协议开销。建连耗时从 SOCKS5 请求到成功响应，包含远程连接目标站点所需的时间，并非服务器 ping。测速依据现有流量，不会定时下载测试文件。浏览器复用的长连接无法迁移到更快的隧道。

## 日常操作

| 菜单 | 功能 |
| --- | --- |
| 开启代理 / 关闭代理 | 启动或结束当前程序管理的 SSH 隧道 |
| 拥塞控制 | 选择跟随服务器、CUBIC 或 BBR，在线切换会重建隧道 |
| 下载 / 上传 | 查看各隧道的速率、活动连接和重试次数 |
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
