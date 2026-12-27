<p align="center">
  <img src="docs/images/foxtunnel.svg" width="92" height="92" alt="FoxTunnel">
</p>
<h1 align="center">FoxTunnel</h1>
<p align="center">Manage SSH tunnels from the Windows tray or macOS menu bar and switch Firefox proxy settings automatically.</p>
<p align="center">
  <a href="https://github.com/GitPupil/FoxTunnel/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/GitPupil/FoxTunnel?color=007969"></a>
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/license-MIT-35546b"></a>
  <a href="https://github.com/GitPupil/FoxTunnel/actions/workflows/build.yml"><img alt="Build" src="https://github.com/GitPupil/FoxTunnel/actions/workflows/build.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/GitPupil/FoxTunnel/actions/workflows/codeql.yml"><img alt="CodeQL" src="https://github.com/GitPupil/FoxTunnel/actions/workflows/codeql.yml/badge.svg?branch=main"></a>
</p>
<p align="center">
  <strong><a href="https://github.com/GitPupil/FoxTunnel/releases/download/v2.6.2/FoxTunnel-Windows-x64.zip">Windows x64</a> &nbsp; · &nbsp; <a href="https://github.com/GitPupil/FoxTunnel/releases/download/v2.6.2/FoxTunnel-macOS-Universal.zip">macOS 13+ · Intel &amp; Apple Silicon</a></strong>
</p>
<p align="center"><a href="README.md">简体中文</a> · <a href="#set-up-firefox">Quick start</a> · <a href="#troubleshooting">FAQ</a> · <a href="ROADMAP.md#english">Roadmap</a> · <a href="CONTRIBUTING.md#english">Contribute</a></p>

FoxTunnel uses system OpenSSH and a per-profile Firefox PAC file. No browser extension or system proxy change is required. It starts manually and stays disconnected on normal launch. FoxTunnel supports English and Simplified Chinese.

Bring an authorized SSH server. Neither archive contains a publisher-signed app and the Mac app is not notarized. [Security](SECURITY.md) · [Changelog](CHANGELOG.md)

![Manage SSH tunnels from the Windows tray or macOS menu bar and switch Firefox proxy settings automatically.](docs/images/demo-en.gif)

*The demo uses a fictional host, sample fingerprint and simulated traffic. Verify your real fingerprint independently.*

> **Disclaimer and acceptable use** · Use FoxTunnel only for lawful, authorized purposes such as research, education, network testing and remote work. Follow applicable laws and service terms. Do not unlawfully bypass access controls, access systems without permission or violate the rights of others.
>
> FoxTunnel is provided as is, without guarantees of anonymity or uninterrupted service. Read the [full disclaimer](DISCLAIMER.md#disclaimer-and-acceptable-use) before use. This notice does not add to or modify the [MIT License](LICENSE).

> **Automatic mode allows direct connections.** When the proxy stops or SSH fails, Firefox may use the local network and reveal your normal public IP. An unexpected exit IP triggers a warning only. Avoid automatic mode if direct connections must be blocked.

## Before you start

FoxTunnel provides no proxy servers, accounts or keys. Use an authorized SSH server that allows TCP forwarding. Verify the archive checksum below and confirm the host fingerprint with the server administrator before connecting. Keep your SSH private key to yourself.

[Contributing](CONTRIBUTING.md) · [Report a bug](https://github.com/GitPupil/FoxTunnel/issues/new/choose) · [Report a vulnerability privately](https://github.com/GitPupil/FoxTunnel/security/advisories/new) · [Privacy policy](PRIVACY.md)

## Privacy and connection modes

On first launch or upgrade, review **Privacy & acceptable use** and the [privacy policy](PRIVACY.md). Third-party IP checks are off by default and optional. Click **Save privacy choices**. Manual only enables tray refresh and browser checks. Automatic and manual also checks on connection and reconnection. Without a check, the expected IP is not compared.

To stop web access when disconnected, choose **Block direct fallback**, save and fully restart Firefox. This covers web requests following the selected profile’s proxy rules, with loopback access retained. It cannot block other apps, WebRTC or browser traffic bypassing the proxy. Choose automatic switching and restart Firefox to revert.

## Download v2.6.2 stable release

The Windows executable and its shortcuts, Mac app, tray, settings, monitor and browser tabs now share the fox logo. Gray means off, amber means connecting, checking or partially available, green means ready, and red indicates a connection or restoration failure.

FoxTunnel backs up matching AliyunTray profiles before migrating them. It preserves the saved port, automatic or manual mode and legacy PAC. Custom or conflicting files are left alone. Quit and reopen Firefox after migration. Fixed false diagnostic warnings for recognized legacy profiles and PAC line endings. The privacy panel collapses after a successful save. Third-party exit IP checks remain off by default.

Third-party IP checks default to off. Automatic switching still allows direct connections. To stop web access on disconnect, select **Block direct fallback** and fully restart Firefox.

[Release notes](https://github.com/GitPupil/FoxTunnel/releases/tag/v2.6.2) · [SHA-256 checksums](https://github.com/GitPupil/FoxTunnel/releases/download/v2.6.2/FoxTunnel-SHA256SUMS.txt)

Download the archive for your platform from the release links below. Each package includes both English and Simplified Chinese. To upgrade, quit the old app before extracting and running this build. FoxTunnel keeps your connection settings and initially follows your system language.

| Platform | Archive | Verification runs |
| --- | --- | --- |
| Windows x64 | [FoxTunnel-Windows-x64.zip](https://github.com/GitPupil/FoxTunnel/releases/download/v2.6.2/FoxTunnel-Windows-x64.zip) | [Windows checksums and rebuild](https://github.com/GitPupil/FoxTunnel/actions/workflows/windows-release.yml) |
| macOS 13+, Intel and Apple Silicon | [FoxTunnel-macOS-Universal.zip](https://github.com/GitPupil/FoxTunnel/releases/download/v2.6.2/FoxTunnel-macOS-Universal.zip) | [Mac installation and SSH login](https://github.com/GitPupil/FoxTunnel/actions/workflows/macos-integration.yml) |

[Desktop tests](https://github.com/GitPupil/FoxTunnel/actions/workflows/ui.yml) cover both interface languages and Firefox routing. Mac installation tests use temporary SSH servers on Intel and Apple Silicon to check key login, the native password dialog and parallel forwarding.

Neither app carries a publisher signature. The Mac app has not been notarized by Apple and macOS may block first launch. Before extracting, run the command for your platform in the download folder and compare the result with the matching entry in the checksum file.

- Windows PowerShell　`Get-FileHash .\FoxTunnel-Windows-x64.zip -Algorithm SHA256`
- macOS Terminal　`shasum -a 256 FoxTunnel-macOS-Universal.zip`

### Upgrading from v2.1

Quit the old app first. FoxTunnel keeps your connection settings. Leave **Server default** selected for ordinary SSH accounts. For multiple concurrent connections, try four tunnels and click the speed row to see how traffic is distributed. Select BBR or CUBIC only on a Linux server you administer.

<details>
<summary>Live monitor on Windows with simulated traffic</summary>

![Live monitor on Windows with simulated traffic](docs/images/monitor-en.png)

</details>

*Live monitor on Windows with simulated traffic*

## Interface language

Choose **System default**, **简体中文** or **English** from the tray, macOS menu bar, settings page or live monitor. The default follows your system UI language, using Simplified Chinese for Chinese locales and English otherwise. The app checks for system changes every 30 seconds. Manual choices apply immediately.

FoxTunnel saves the choice in `language.txt` next to the connection file. No form submission or restart is needed. Open pages sync while their sessions are valid, preserving unsaved inputs. The disclaimer remains bilingual.

## Set up Firefox

1. Use an authorized SSH server that permits dynamic forwarding. Install OpenSSH, curl and Firefox. Start Firefox once to create a profile.
2. Extract the v2.6.2 archive. Open `FoxTunnel.exe` on Windows or move `FoxTunnel.app` to Applications on Mac. First launch opens a wizard. Existing users can test from **Connection and Firefox settings**.
3. Choose a private key or SSH defaults for aliases and agents. For **SSH password**, enter the real hostname or IP, port (default 22) and username. Password mode skips SSH configuration files and requires the server to allow password authentication. Use the native prompt for testing and again when starting the proxy. Tunnels share the password for that session only. The wizard starts with four tunnels and selects a free local port if 1080 is busy.
4. Click **Test connection**. Compare any new SHA-256 host fingerprint independently with the server console or administrator. Confirm only an exact match. Confirmation appends the host key to `~/.ssh/known_hosts` even if authentication later fails. For jump hosts or unsupported SSH setups, verify using system SSH first. The test checks login and a temporary local SOCKS5 listener. It does not verify external forwarding or exit IP.
5. Select **Next · Firefox**. Verify the profile and action before saving. Automatic switching is preselected when a profile exists. Select **Keep current settings** to skip browser changes. After changing the proxy mode, fully quit and restart Firefox once.
6. Select **Start proxy** (connect). If IP checks are enabled, use **Check exit IP in Firefox** to check the browser exit IP. In automatic switching mode, select **Stop proxy** (disconnect) and reload the same page to check the direct route. Existing connections may need to be reopened.

<details>
<summary>First-run wizard with example data</summary>

![First-run wizard with example data](docs/images/wizard-en.png)

</details>

<details>
<summary>FoxTunnel settings page with example data</summary>

![FoxTunnel settings page with example data](docs/images/settings-en.png)

</details>

The example hostname and IP are placeholders. The local settings page expires after ten minutes.

## Manage servers

1. In **Connection and Firefox settings**, choose **Add server** and give it a unique name. Enter the address and login method, test the connection and choose **Save server**. This leaves the current connection unchanged.
2. Choose a server in the list to edit its details. To connect to it, stop the proxy, select **Use this server**, then **Start proxy** from the tray. The tray shows the selected name. That choice persists after quitting.
3. A secondary server can be deleted after confirmation. Switch to a different server before deleting the current one. Deletion keeps the key file and SSH trust record.

Each entry retains its own SSH details, expected IP, tunnel count and congestion mode. All share the same local SOCKS5 port and Firefox settings. Only one server is selected at a time. Secrets are never copied between entries. Back up `connection.json` before downgrading. Older builds may discard secondary entries on save.

<details>
<summary>Managing a secondary server</summary>

![Managing a secondary server](docs/images/servers-en.png)

</details>

## Load balancing

Disconnect, click the mode row or **Connection and Firefox settings**, and choose **Load balancing**. Select standard (1), balanced (4), high speed (8) or a custom count (1–16). Save and reconnect. Existing configurations use one tunnel by default. No browser restart is needed when only the count changes.

One SOCKS5 endpoint distributes new TCP connections among independent SSH processes on temporary loopback ports. New connections are assigned using observed throughput, SOCKS5 setup latency and active load. Stale samples return to neutral weights. Ties rotate. One connection stays on one tunnel. Start with four if your server allows multiple sessions.

The tray displays available/desired tunnels. Remaining tunnels accept new connections after a failure. Refresh affected pages. Temporary failures retry after 2 seconds with exponential backoff capped at 60 seconds. Authentication and host key failures require attention. Manual stop or quit cancels retries. If all tunnels fail, Firefox automatic mode may connect directly. Each exit check samples one tunnel.

## Server congestion control

The tray offers server default (the initial setting), CUBIC and BBR. The choice is saved locally. Switching while connected rebuilds the tunnels and may allow direct fallback in Firefox. Switching while stopped does not start the proxy. Server default runs no remote commands.

Explicit modes require an authorized Linux host with Python 3, ss and privileges to change the runtime TCP default and manage kernel modules as needed. One additional SSH connection coordinates the change. Other new TCP connections may inherit the temporary default during setup or reconnect. Each tunnel verifies the algorithm before use. The helper restores the default after each batch, limits each change window to 35 seconds and attempts to unload only modules it loaded when you stop. No persistent configuration is written. A busy module is never forcibly removed.

Only one managed session may run per server. Workers reconnect independently. If the management channel fails, check the server default before restarting the proxy. The remote helper attempts cleanup on EOF or timeout. A forced kill on the server can prevent cleanup.

## Live monitor

Click the download/upload rate row to open a loopback-only dashboard. Every second it shows total and per-tunnel speeds, availability, connections, setup time and retries. Reopen it after two hours. Counters include SOCKS overhead. Setup time includes the remote destination connection and is distinct from ping. Metrics use existing traffic and remain in memory. Long-lived streams stay on their original tunnel.

## Tray controls

| Menu | Action |
| --- | --- |
| Start proxy / Stop proxy | Start or stop the SSH tunnel managed by FoxTunnel |
| Congestion control | Choose server default, CUBIC or BBR. Switching rebuilds active tunnels. |
| ↓ / ↑ | Check per-tunnel throughput, active connections and retries |
| Refresh exit IP | Check the proxy exit IP through SOCKS5 |
| Check exit IP in Firefox | Check a new request in Firefox |
| Connection and Firefox settings | View errors and settings. Disconnect before changing the connection |
| Stop proxy and quit | Stop the tunnel and quit |

Green indicates a ready tunnel. Read the status to see whether the exit was checked. Orange indicates a pending check or a problem. Gray means disconnected. Check your SSH login and port availability if startup fails. Loopback port `47183` is reserved for single-instance detection. In manual proxy mode, stopping SSH can leave Firefox offline.

## Upgrade and removal

Quit AliyunTray before launching FoxTunnel. Without a new configuration, FoxTunnel reads legacy settings until the first save. It leaves the original connection file in place. New configuration paths are `%APPDATA%\FoxTunnel\connection.json` on Windows and `~/Library/Application Support/FoxTunnel/connection.json` on Mac.

Automatic mode manages `user.js` and `FoxTunnel.pac` in the selected Firefox profile. The app refuses to overwrite unrelated user.js files. To uninstall, locate the root directory via `about:profiles`, quit both apps and back up the profile. Move aside only files created by FoxTunnel or its predecessor (including legacy `AliyunTray.pac` if applicable). Reopen Firefox, restore your previous network settings and remove the application and its configuration directory as needed.

## Troubleshooting

**Do I send my private key to the maintainer?** No. Use your own authorized server and account. Keep the private key on your device. The administrator only needs your public key. Never paste credentials or real settings in an issue.

**Why is the tunnel ready without an exit IP?** Third-party checks default to off. Select **Manual only** under **Privacy & acceptable use**, save and refresh from the tray. A browser check may use your direct route.

**What happens when I stop the proxy?** Automatic mode permits direct access. Block direct fallback stops non-loopback web requests following Firefox proxy rules. Fully restart Firefox after changing modes. Other apps remain outside its scope.

**How do I open it after restarting my computer?** Run the extracted `FoxTunnel.exe` on Windows or open `FoxTunnel.app` from Applications on macOS. FoxTunnel does not register for startup. Start the proxy manually from the tray or menu bar.

**Local diagnostics** checks standard locations for OpenSSH, ssh-keyscan, curl, Firefox and the system dialog tool. It checks Firefox profiles and the saved port. With the proxy stopped, **Repair saved settings** replaces an occupied port and synchronizes managed Firefox files. Restart Firefox afterwards. Custom files stay untouched. Install missing software separately. Use **Auto-select** in advanced settings to choose a port before saving.

**Firefox still uses the direct route.** Check the selected profile in `about:profiles`, restart Firefox after applying the settings and open a new connection. Automatic mode permits direct traffic when the proxy is unavailable.

**The proxy will not start.** Check the error in Settings. Verify the host fingerprint and noninteractive SSH login, then check whether another program has the local port. Leave congestion control on Server default for ordinary accounts.

**Why is one download still slow?** Each connection uses one tunnel. Extra tunnels can help concurrent requests. Compare speeds in the monitor before increasing the count.

[Desktop UI checks](https://github.com/GitPupil/FoxTunnel/actions/workflows/ui.yml) run manually with simulated tunnels. They cover menu commands, bilingual pages and Firefox routing. They do not verify installer trust or a live SSH server.

## Automated checks and roadmap

- [SSH and stability tests](ci/ssh/README.md) use disposable servers to check login, reconnection, parallel requests and resource cleanup.
- [CodeQL](https://github.com/GitPupil/FoxTunnel/actions/workflows/codeql.yml) analyzes Go, Python and Actions workflows. [govulncheck](https://github.com/GitPupil/FoxTunnel/actions/workflows/go-vuln.yml) covers Windows x64 and both Mac architectures. Dependabot checks weekly for updates.
- [Roadmap](ROADMAP.md#english) · [Suggest a feature](https://github.com/GitPupil/FoxTunnel/issues/new/choose)

## Build from source

Use Windows or macOS with the Go toolchain specified by go.mod and Python 3.10 or newer. Run these commands from the repository root.

[Repository layout and contributing](CONTRIBUTING.md) · To build just the current platform, run `go generate ./cmd/foxtunnel` then `go build ./cmd/foxtunnel` from the repository root.

```sh
go mod download
go mod verify
go vet ./...
go test ./...
python scripts/package.py
```

Use `python3` if needed. The script writes both archives and their checksum file to `dist/`. Optionally run `python ci/ui/test_switch.py` with Firefox installed. It uses a temporary profile and local test servers. Set `FIREFOX_BIN` to override the executable path. Default unit tests require no SSH account.

FoxTunnel is MIT licensed. Packages include Go, purego and systray license texts in `licenses/`. This independent project is unaffiliated with Mozilla and cloud providers.
