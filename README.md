<p align="center">
  <img src="docs/images/foxtunnel.svg" width="92" height="92" alt="FoxTunnel">
</p>
<h1 align="center">FoxTunnel</h1>
<p align="center">在 Windows 托盘或 macOS 菜单栏管理 SSH 隧道，让 Firefox 自动切换代理。</p>
<p align="center">
  <a href="https://github.com/GitPupil/FoxTunnel/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/GitPupil/FoxTunnel?color=007969"></a>
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/license-MIT-35546b"></a>
  <a href="https://github.com/GitPupil/FoxTunnel/actions/workflows/build.yml"><img alt="Build" src="https://github.com/GitPupil/FoxTunnel/actions/workflows/build.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/GitPupil/FoxTunnel/actions/workflows/codeql.yml"><img alt="CodeQL" src="https://github.com/GitPupil/FoxTunnel/actions/workflows/codeql.yml/badge.svg?branch=main"></a>
</p>
<p align="center">
  <strong><a href="https://github.com/GitPupil/FoxTunnel/releases/download/v2.6.2/FoxTunnel-Windows-x64.zip">Windows x64</a> &nbsp; · &nbsp; <a href="https://github.com/GitPupil/FoxTunnel/releases/download/v2.6.2/FoxTunnel-macOS-Universal.zip">macOS 13+ · Intel &amp; Apple Silicon</a></strong>
</p>
<p align="center"><a href="README.en.md">English</a> · <a href="#第一次使用">快速上手</a> · <a href="#常见问题">常见问题</a> · <a href="ROADMAP.md">路线图</a> · <a href="CONTRIBUTING.md">参与贡献</a></p>

FoxTunnel 使用系统 OpenSSH 在本机建立 SOCKS5 隧道。它可以单独配置一个 Firefox 用户配置文件，无需安装浏览器扩展，也不改系统代理。程序由你手动启动，平时打开程序不会自动连接。

需要自备已获授权的 SSH 服务器。两个安装包均无发行者证书签名，Mac 版未经 Apple 公证。 [安全说明](SECURITY.md) · [更新记录](CHANGELOG.md)

![在 Windows 托盘或 macOS 菜单栏管理 SSH 隧道，让 Firefox 自动切换代理。](docs/images/demo-zh.gif)

*操作演示使用虚构服务器、示例指纹和模拟流量。实际连接时请独立核对指纹。*

> **免责声明与使用规范** · 仅限科研、教学、网络测试、远程办公等合法且获授权的用途。请遵守适用法律法规和服务条款，不得非法绕过访问限制、未经授权访问系统或侵犯他人权益。
>
> 软件按现状提供，不保证匿名性或服务连续性。使用前请阅读[完整声明](DISCLAIMER.md)。本声明不增加或修改 [MIT 许可证](LICENSE) 的授权条件。

> **自动模式允许直连。** 如果代理关闭或 SSH 意外中断，Firefox 可能改用本地网络，网站会看到当前网络的公网 IP。出口 IP 不匹配只触发提示。需要阻止直连时请勿依赖自动模式。

## 开始之前

FoxTunnel 不提供代理节点、账号或密钥。请准备一台你有权使用且允许 TCP 转发的 SSH 服务器。安装前核对下方 SHA-256，首次连接时向服务器管理员核对主机指纹。不要把 SSH 私钥交给他人。

[贡献指南](CONTRIBUTING.md) · [报告普通问题](https://github.com/GitPupil/FoxTunnel/issues/new/choose) · [私密报告漏洞](https://github.com/GitPupil/FoxTunnel/security/advisories/new) · [隐私政策](PRIVACY.md)

## 隐私与连接模式

首次启动或升级后请查看设置顶部的 **隐私与使用须知** 和[隐私政策](PRIVACY.md)。第三方出口 IP 查询默认关闭，无需开启即可连接。选好后点击 **保存隐私选项**。仅手动允许托盘刷新和浏览器检测。自动及手动还会在连接、重连时查询。未查询时不核对预期出口。

如需断线时停止网页访问，在 Firefox 配置中选择 **禁止直连回退**，保存并完全重启 Firefox。该规则仅覆盖所选配置中遵循代理规则的网页请求，保留本机回环访问。它不能阻止其他应用、WebRTC 或浏览器绕过代理的流量。恢复原行为可改选自动切换并重启 Firefox。

## 下载正式版 v2.6.2

Windows 程序和快捷方式、Mac 应用、托盘、设置页、监控页和浏览器标签页统一使用狐狸图标。托盘灰色表示关闭，橙色表示连接中、检测中或部分可用，绿色表示就绪，红色表示连接失败或恢复异常。

首次识别出与已保存端口匹配的旧版 AliyunTray 托管配置时，先备份再迁移，保留原有自动或手动模式及旧 PAC。自定义或冲突文件不自动覆盖。迁移后请完全退出并重新打开 Firefox。 修复旧版配置和 PAC 换行差异导致的诊断误报。隐私面板保存成功后自动收起，第三方出口 IP 查询仍默认关闭。

第三方出口 IP 查询默认关闭，Firefox 自动切换仍允许直连。需要断线时停止网页访问，请选择“禁止直连回退”并完全重启 Firefox。

[中英文发布说明](https://github.com/GitPupil/FoxTunnel/releases/tag/v2.6.2) · [SHA-256 校验文件](https://github.com/GitPupil/FoxTunnel/releases/download/v2.6.2/FoxTunnel-SHA256SUMS.txt)

从下表对应的 GitHub Release 下载。每个平台只需一个安装包，内含简体中文和英文。升级时先退出旧版，再解压并启动新版。原有连接设置会保留，首次启动默认跟随系统语言。

| 平台 | 安装包 | 验证记录 |
| --- | --- | --- |
| Windows x64 | [FoxTunnel-Windows-x64.zip](https://github.com/GitPupil/FoxTunnel/releases/download/v2.6.2/FoxTunnel-Windows-x64.zip) | [Windows 校验与重编译](https://github.com/GitPupil/FoxTunnel/actions/workflows/windows-release.yml) |
| macOS 13+，Intel 和 Apple Silicon | [FoxTunnel-macOS-Universal.zip](https://github.com/GitPupil/FoxTunnel/releases/download/v2.6.2/FoxTunnel-macOS-Universal.zip) | [Mac 安装与 SSH 登录](https://github.com/GitPupil/FoxTunnel/actions/workflows/macos-integration.yml) |

[双平台界面测试](https://github.com/GitPupil/FoxTunnel/actions/workflows/ui.yml)覆盖中英文界面和 Firefox 路由。Mac 安装测试在 Intel 和 Apple Silicon 上使用临时 SSH 服务器，检查密钥登录、原生密码弹窗和并发转发。

两个应用均无发行者证书签名，Mac 版未经过 Apple 公证，macOS 可能阻止首次启动。解压前可在下载目录运行以下命令，将结果与上方校验文件中同名文件的值逐字比对。

- Windows PowerShell　`Get-FileHash .\FoxTunnel-Windows-x64.zip -Algorithm SHA256`
- macOS 终端　`shasum -a 256 FoxTunnel-macOS-Universal.zip`

### 从 v2.1 升级

退出旧版后再打开新版，原连接设置会保留。首次使用建议保留 **跟随服务器默认配置**，这个选项无需服务器管理权限。需要同时处理多条连接时，可先试 4 条隧道，点击托盘网速行查看各条隧道的负载。只有在你负责管理的 Linux 服务器上才考虑指定 BBR 或 CUBIC。

<details>
<summary>macOS 隧道监控，图中为模拟流量</summary>

![macOS 隧道监控，图中为模拟流量](docs/images/monitor.png)

</details>

*macOS 隧道监控，图中为模拟流量*

## 界面语言

在托盘、Mac 菜单栏、设置页或监控页选择 **跟随系统**、**简体中文** 或 **English**。初次启动会跟随系统。中文环境使用简体中文，其他语言使用英文。程序每 30 秒重新检查系统语言，手动选择立即生效。

语言偏好保存在配置目录的 `language.txt`，不需要点击“保存设置”。切换不会重启代理或 Firefox。已打开且仍有效的本机页面会同步更新，未保存的输入会保留。免责声明保留中英文对照。

## 第一次使用

1. 准备一台允许 SSH 动态端口转发的服务器。确认本机已安装 OpenSSH 客户端、curl 和 Firefox，先运行一次 Firefox 创建配置。建议使用专用普通账户。
2. 解压 v2.6.2 正式版安装包，Windows 运行 `FoxTunnel.exe`，Mac 将 `FoxTunnel.app` 拖入“应用程序”再打开。首次启动会进入向导。已有配置时，从 **连接与 Firefox 设置** 也能测试连接。
3. 选用私钥或 SSH 配置可继续使用别名和 SSH Agent。选择 **SSH 密码** 时，填写真实域名或 IP、端口（默认 22）和用户名。此模式跳过 SSH 配置文件，要求服务器允许密码认证。测试和开启代理时分别在系统弹窗中输入密码，同一会话的隧道共用一次输入。向导默认 4 条隧道，1080 被占用时自动选择可用本机端口。
4. 点击 **测试连接**。首次出现主机指纹时，通过服务器控制台或管理员独立核对 SHA-256 指纹，完全一致再确认。确认会立即追加主机公钥到 `~/.ssh/known_hosts`，即使随后登录失败也会保留。跳板机等无法自动核对的配置请先用系统 SSH 验证。测试只检查登录和临时本机 SOCKS5 响应，不验证外网转发或出口 IP。
5. 点击 **下一步 · Firefox**，核对浏览器配置和保存动作。发现配置时向导会预选自动切换。选择 **保持现状** 可跳过浏览器修改。更改代理模式后请完全退出 Firefox 并重开一次。
6. 点击托盘或菜单栏里的 **开启代理**。如已允许出口查询，可选择 **用 Firefox 查看实际出口**，对照服务器公网 IP。自动模式下关闭代理后刷新页面，可能看到本地出口。已有长连接可能需要重新建立。

<details>
<summary>首次使用向导，示例指纹仅供演示</summary>

![首次使用向导，示例指纹仅供演示](docs/images/wizard.png)

</details>

<details>
<summary>FoxTunnel 本机连接与 Firefox 设置页，使用示例地址</summary>

![FoxTunnel 本机连接与 Firefox 设置页，使用示例地址](docs/images/settings.png)

</details>

图中的域名、用户名和 IP 是示例值。“保持现状”会保留已有浏览器设置。设置页十分钟后失效，可以从菜单重新打开。

## 管理多台服务器

1. 在 **连接与 Firefox 设置** 中点击 **新增服务器**，填写便于识别的名称、地址和登录方式。测试连接后点击 **保存服务器**。保存备用配置不会切换当前连接。
2. 在列表中选择服务器可以编辑或重命名。要使用它，请先关闭代理，点击 **切换到此服务器**，再从托盘点击 **开启代理**。托盘会显示当前名称，退出后会记住选择。
3. 删除备用服务器需要确认。要删除当前服务器，请先切换到另一台。删除配置会保留私钥文件和 SSH 主机信任记录。

每台服务器分别保存 SSH 参数、预期出口 IP、隧道数量和拥塞控制选项。所有服务器共用本机 SOCKS5 端口和 Firefox 设置，每次使用一台。密码不会跨服务器复用。降级前请备份 `connection.json`，旧版本保存设置时可能丢失备用配置。

<details>
<summary>管理备用服务器</summary>

![管理备用服务器](docs/images/servers.png)

</details>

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

绿色表示隧道就绪，是否核对出口以状态文字为准，橙色表示连接中、检测中或异常，灰色表示已关闭。若开启失败，检查 SSH 登录、主机指纹和端口占用。程序另用回环端口 `47183` 防止重复启动。手动代理模式下关闭隧道后 Firefox 可能无法联网。

## 升级和移除

- 先退出旧版。若没有 FoxTunnel 配置，程序会尝试读取旧版 AliyunTray 的连接参数。首次保存时写到新目录，保留原文件。不要同时运行两个版本。
- Windows 配置为 `%APPDATA%\FoxTunnel\connection.json`，Mac 为 `~/Library/Application Support/FoxTunnel/connection.json`。
- 选择自动切换后，程序在所选 Firefox 配置目录管理 `user.js` 和 `FoxTunnel.pac`。遇到其他来源的 `user.js` 会拒绝覆盖。可通过 Firefox 的 `about:profiles` 找到对应的根目录。
- 卸载时完全退出程序和 Firefox。先备份，再移走确认由本程序生成的 `user.js` 和 PAC 文件，旧版可能名为 `AliyunTray.pac`。重开浏览器并在网络设置恢复原代理选项。随后按需删除应用和本机配置目录。

## 常见问题

**需要把私钥发给项目维护者吗？** 不需要。使用你自己的账号和已获授权的服务器。私钥留在本机，管理员只需你的公钥。不要把私钥、密码或真实配置贴进 Issue。

**为什么已连接却看不到出口 IP？** 第三方查询默认关闭。需要核对时在“隐私与使用须知”选择“仅手动”，保存后从托盘刷新。浏览器检测可能经本地网络直连。

**关闭代理后 Firefox 会怎样？** 自动模式允许直连。禁止直连回退会阻断遵循代理规则的非回环网页请求。切换模式后请完全重启 Firefox，其他应用不受此设置保护。

**重启电脑后怎么打开？** Windows 运行解压目录中的 `FoxTunnel.exe`，macOS 从应用程序打开 `FoxTunnel.app`。程序不注册开机自启，打开后从托盘或菜单栏手动连接。

**本机诊断** 会检查标准安装位置的 OpenSSH、ssh-keyscan、curl、Firefox 和系统弹窗工具，并检查 Firefox 配置及已保存的端口。关闭代理后可用 **一键修复已保存设置** 替换被占用的端口并同步已托管的 Firefox 文件。完成后重启 Firefox。自定义文件会保留，缺失的软件需另行安装。也可在高级设置中点击 **自动选择**，保存后生效。

**开启后 Firefox 仍显示本地 IP？** 在 `about:profiles` 核对所选配置。首次应用后完全退出并重开 Firefox，再建立新连接。自动模式在代理不可用时允许直连。

**代理启动失败？** 查看设置页的错误提示，核对主机指纹、免交互 SSH 登录和本机端口占用情况。普通账户建议选“跟随服务器默认配置”。

**增加隧道后单个下载仍然慢？** 一条连接只走一条隧道。多隧道更适合并发请求，可先在监控页查看各条隧道的负载再调整数量。

[桌面界面自动测试](https://github.com/GitPupil/FoxTunnel/actions/workflows/ui.yml) 可手动运行，使用模拟隧道检查菜单命令、双语页面和 Firefox 路由。安装包信任提示和真实 SSH 服务器连接需另行验证。

## 自动验证与路线图

- [真实 SSH 与稳定性测试](ci/ssh/README.md)使用临时服务器核对登录、重连、并发请求和资源释放。
- [CodeQL](https://github.com/GitPupil/FoxTunnel/actions/workflows/codeql.yml) 检查 Go、Python 和工作流代码。[govulncheck](https://github.com/GitPupil/FoxTunnel/actions/workflows/go-vuln.yml) 覆盖 Windows x64、Mac Intel 与 Apple Silicon。Dependabot 每周检查依赖更新。
- [查看开发路线图](ROADMAP.md) · [提交功能建议](https://github.com/GitPupil/FoxTunnel/issues/new/choose)

## 从源码构建

使用 Windows 或 macOS、go.mod 指定的 Go 工具链和 Python 3.10+。在仓库根目录执行以下命令。

[目录结构与开发说明](CONTRIBUTING.md) · 仅构建当前平台时，在仓库根目录运行 `go generate ./cmd/foxtunnel`，再运行 `go build ./cmd/foxtunnel`。

```sh
go mod download
go mod verify
go vet ./...
go test ./...
python scripts/package.py
```

如系统使用 `python3`，请替换命令名。脚本在 `dist/` 生成两个平台的 ZIP 和校验文件。可选运行 `python ci/ui/test_switch.py`，在独立的临时 Firefox 配置和回环测试服务中验证切换。可通过环境变量 `FIREFOX_BIN` 指定浏览器路径。常规单元测试不需要 SSH 账户。

项目代码采用 MIT 许可证。分发包在 `licenses/` 保留 Go、purego 和 systray 的许可文本。FoxTunnel 是独立项目，与 Mozilla 或云服务商无隶属关系。
