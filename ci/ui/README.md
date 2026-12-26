# FoxTunnel desktop UI

Maintainers can open **Actions → FoxTunnel desktop UI → Run workflow** on main or a version tag starting with `v`.
This workflow has no push, pull request, build or release trigger. It uses read-only
repository permissions. The existing build does not depend on it.

Each runner saves eight full-page screenshots, results.json and test-report.html in
FoxTunnel-UI-Windows or FoxTunnel-UI-macOS for 14 days. Extract the artifact before
opening the HTML file. The screenshots show settings, monitor, server management and first-run pages. No desktop
or personal profiles are captured.

- A temporary source copy adds test hooks to the real tray callbacks. Win32 tests read
  HMENU labels and enabled states and send WM_COMMAND. If Explorer is absent the test
  reports that it cannot check the notification area. macOS uses NSMenuItem and
  performActionForItemAtIndex on the main thread. Neither test automates mouse placement.
- The app starts and stops four loopback SOCKS greeting stubs in place of SSH, uses a
  local readiness probe instead of external exit checks and exercises live language
  switching. The browser uses a separate temporary profile and deterministic monitor
  data. Saving a congestion algorithm does not change any server.
- Playwright exercises the loopback settings and dashboard, including bilingual labels,
  server creation, renaming, switching, deletion, the wizard with simulated dialog and SSH responses, unsaved inputs, the disclosure and configuration persistence. test_switch.py checks
  Firefox PAC routing using a temporary loopback port assigned by the OS.
- No GitHub release files are changed. This does not validate Gatekeeper, notarization,
  real SSH performance or the physical desktop appearance of the tray icon.

Run locally on Windows or macOS with the Go version from go.mod and Python 3.12 in a
virtual environment.

```
go mod download
go mod verify
python -m pip install playwright==1.56.0
python -m playwright install firefox
python ci/ui/run.py
```

Local output is under dist/ui-report. For local debugging with installed Chrome set
UI_LOCAL_CHROME=1 and point FIREFOX_BIN at an installed Firefox executable.
If a Go hook location changes, build_fixture.py fails explicitly. Update the fixture
alongside the UI before the next manual run.
