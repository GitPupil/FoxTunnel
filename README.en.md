# FoxTunnel

**Switch an SSH SOCKS5 tunnel from the Windows tray or macOS menu bar and let Firefox follow.**

[简体中文](README.md) · [Security and privacy](SECURITY.md) · [Changelog](CHANGELOG.md) · [MIT license](LICENSE)

FoxTunnel uses system OpenSSH and a per-profile Firefox PAC file. No browser extension or system proxy change is required. It starts manually and stays disconnected on normal launch. FoxTunnel supports English and Simplified Chinese.

> **Disclaimer and acceptable use** · Use FoxTunnel only for lawful, authorized purposes such as research, education, network testing and remote work. Follow applicable laws and service terms. Do not unlawfully bypass access controls, access systems without permission or violate the rights of others.
>
> FoxTunnel is provided as is, without guarantees of anonymity or uninterrupted service. Read the [full disclaimer](DISCLAIMER.md#disclaimer-and-acceptable-use) before use. This notice does not add to or modify the [MIT License](LICENSE).

> **Automatic mode allows direct connections.** When the proxy stops or SSH fails, Firefox may use the local network and reveal your normal public IP. An unexpected exit IP triggers a warning only. Avoid automatic mode if direct connections must be blocked.

## Download v2.4.0 · Stable

Switch languages while connected, balance new connections across 1–16 tunnels and check live traffic from the menu. This release disables SSH `LocalCommand` for FoxTunnel sessions.

[Release notes](https://github.com/GitPupil/FoxTunnel/releases/tag/v2.4.0) · [SHA-256 checksums](https://github.com/GitPupil/FoxTunnel/releases/download/v2.4.0/FoxTunnel-SHA256SUMS.txt)

Sign in with a GitHub account that has access to this private repository. Each package includes both English and Simplified Chinese. To upgrade, quit the old app before extracting and running this build. FoxTunnel keeps your connection settings and initially follows your system language.

| Platform | Archive | Verification |
| --- | --- | --- |
| Windows x64 | [FoxTunnel-Windows-x64.zip](https://github.com/GitPupil/FoxTunnel/releases/download/v2.4.0/FoxTunnel-Windows-x64.zip) | Tested on Windows |
| macOS 13+, Intel and Apple Silicon | [FoxTunnel-macOS-Universal.zip](https://github.com/GitPupil/FoxTunnel/releases/download/v2.4.0/FoxTunnel-macOS-Universal.zip) | Automated macOS UI checks · manual installation pending |

Neither app carries a publisher signature. The Mac app has not been notarized by Apple. Before extracting, run the command for your platform in the download folder and compare the result with the matching entry in the checksum file.

- Windows PowerShell　`Get-FileHash .\FoxTunnel-Windows-x64.zip -Algorithm SHA256`
- macOS Terminal　`shasum -a 256 FoxTunnel-macOS-Universal.zip`

### Upgrading from v2.1

Quit the old app first. FoxTunnel keeps your connection settings. Leave **Server default** selected for ordinary SSH accounts. For multiple concurrent connections, try four tunnels and click the speed row to see how traffic is distributed. Select BBR or CUBIC only on a Linux server you administer.

![Live monitor on Windows with simulated traffic](docs/images/monitor-en.png)

*Live monitor on Windows with simulated traffic*

## Interface language

Choose **System default**, **简体中文** or **English** from the tray, macOS menu bar, settings page or live monitor. The default follows your system UI language, using Simplified Chinese for Chinese locales and English otherwise. The app checks for system changes every 30 seconds. Manual choices apply immediately.

FoxTunnel saves the choice in `language.txt` next to the connection file. No form submission or restart is needed. Open pages sync while their sessions are valid, preserving unsaved inputs. The disclaimer remains bilingual.

## Set up Firefox

1. Use an authorized SSH server that permits dynamic forwarding. Install OpenSSH, curl and Firefox. Start Firefox once to create a profile.
2. Test SSH with your own details, for example `ssh tunnel@ssh.example.com`. Verify the server fingerprint independently. Use a dedicated unprivileged account and a key or SSH agent that can authenticate noninteractively.
3. Extract and run `FoxTunnel.exe` on Windows. On Mac, move `FoxTunnel.app` to Applications and launch it. The local settings page opens on first use. To reopen it, select **Connection and Firefox settings**.
4. Enter a hostname or SSH alias. Leave username, SSH port and key path blank to use your SSH defaults. Enter a key path only, never the private key contents. The local SOCKS5 port defaults to `1080`.
5. Choose the intended Firefox profile. Under **Action on save**, select **Enable automatic switching**, then **Save settings**. Fully quit and reopen Firefox once. The default **Keep current settings** leaves browser settings unchanged.
6. Select **Start proxy** (connect). Use **Check exit IP in Firefox** to check the browser exit IP. Select **Stop proxy** (disconnect) and reload the same page to check the direct route. Existing connections may need to be reopened.

![FoxTunnel settings page with example data](docs/images/settings-en.png)

The example hostname and IP are placeholders. The local settings page expires after ten minutes.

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

Green means the exit check passed. Orange indicates a pending check or a problem. Gray means disconnected. Check your SSH login and port availability if startup fails. Loopback port `47183` is reserved for single-instance detection. In manual proxy mode, stopping SSH can leave Firefox offline.

## Upgrade and removal

Quit AliyunTray before launching FoxTunnel. Without a new configuration, FoxTunnel reads legacy settings until the first save. It leaves the original connection file in place. New configuration paths are `%APPDATA%\FoxTunnel\connection.json` on Windows and `~/Library/Application Support/FoxTunnel/connection.json` on Mac.

Automatic mode manages `user.js` and `FoxTunnel.pac` in the selected Firefox profile. The app refuses to overwrite unrelated user.js files. To uninstall, locate the root directory via `about:profiles`, quit both apps and back up the profile. Move aside only files created by FoxTunnel or its predecessor (including legacy `AliyunTray.pac` if applicable). Reopen Firefox, restore your previous network settings and remove the application and its configuration directory as needed.

## Troubleshooting

**Firefox still uses the direct route.** Check the selected profile in `about:profiles`, restart Firefox after applying the settings and open a new connection. Automatic mode permits direct traffic when the proxy is unavailable.

**The proxy will not start.** Check the error in Settings. Verify the host fingerprint and noninteractive SSH login, then check whether another program has the local port. Leave congestion control on Server default for ordinary accounts.

**Why is one download still slow?** Each connection uses one tunnel. Extra tunnels can help concurrent requests. Compare speeds in the monitor before increasing the count.

[Desktop UI checks](https://github.com/GitPupil/FoxTunnel/actions/workflows/ui.yml) run manually with simulated tunnels. They cover menu commands, bilingual pages and Firefox routing. They do not verify installer trust or a live SSH server.

## Build from source

Use Windows or macOS with the Go toolchain specified by go.mod and Python 3.10 or newer. Run these commands from the repository root.

```sh
go mod download
go mod verify
go vet ./...
go test ./...
python package.py
```

Use `python3` if needed. The script writes both archives and their checksum file to `dist/`. Optionally run `python test_switch.py` with Firefox installed. It uses a temporary profile and local test servers. Set `FIREFOX_BIN` to override the executable path. Default unit tests require no SSH account.

FoxTunnel is MIT licensed. Packages include Go, purego and systray license texts in `licenses/`. This independent project is unaffiliated with Mozilla and cloud providers.
