"""Build a disposable instrumented FoxTunnel without editing the checkout."""
from pathlib import Path
import os
import shutil
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[2]
FIXTURES = Path(__file__).with_name("testdata")


def patch(path, original, replacement):
    text = path.read_text(encoding="utf8")
    if text.count(original) != 1:
        raise RuntimeError(f"Update UI instrumentation for {path.name}: {original!r}")
    path.write_text(text.replace(original, replacement), encoding="utf8")


def build(tmp, target=None):
    target = target or ("darwin" if sys.platform == "darwin" else "windows")
    module = tmp / "source"
    module.mkdir()
    for name in ("go.mod", "go.sum", "assets.go", "icons_windows.go", "icons_darwin.go", "PRIVACY.md", "DISCLAIMER.md"):
        shutil.copyfile(ROOT / name, module / name)
    for name in ("cmd", "internal", "ui"):
        shutil.copytree(ROOT / name, module / name,
                        ignore=shutil.ignore_patterns("*_test.go", "__pycache__"))
    (module / "docs/images").mkdir(parents=True)
    shutil.copyfile(ROOT / "docs/images/foxtunnel.svg", module / "docs/images/foxtunnel.svg")
    src = module / "internal/app"
    shutil.copyfile(FIXTURES / "driver.go", src / "driver.go")
    patch(src / "main.go", "func Run() {", "func Run() { if uiSetup(){return}")
    patch(src / "main.go", '"127.0.0.1:47183"', '"127.0.0.1:0"')
    patch(src / f"tray_{target}.go", "func alert(s string) {",
          'func alert(s string) {panic(s)}\nfunc unusedAlert(s string){')
    patch(src / "main.go", "func probe(ctx context.Context, c Config) (string, string) {",
          'func probe(ctx context.Context, c Config) (string, string) {panic("unexpected external IP query")}\nfunc unusedProbe(ctx context.Context, c Config) (string, string) {')
    patch(src / "pool.go", 'tool("ssh"), args...', 'os.Args[0], "stub", cfg.addr()')
    patch(src / "pool.go", '"os/exec"', '"os/exec"; "os"')
    patch(src / "pool.go", 'args := cfg.args()', '')
    patch(src / "pool.go", 'args = cfg.remoteArgs(verifyScript, true)', 'panic("no remote commands in UI tests")')
    patch(src / "settings.go", "openURL(origin+path, false)", "recordPage(origin+path, monitorOnly)")
    patch(src / "settings.go", "Encode(readings())", "Encode(fixtureMetrics())")
    env = dict(os.environ, GOOS=target, CGO_ENABLED="0")
    if target == "windows":
        env["GOARCH"] = "amd64"
        subprocess.run(["go", "mod", "vendor"], cwd=module, env=env, check=True)
        tray = module / "vendor/github.com/energye/systray"
        shutil.copyfile(FIXTURES / "menu_windows.go", tray / "ui_windows.go")
        # Service desktops may have no Explorer notification area. Still create
        # and query the real HMENU and dispatch WM_COMMAND to the tray window.
        patch(tray / "systray_windows.go", "return t.nid.add()",
              '''if err:=t.nid.add(); err!=nil {
                shell,_,_:=u32.NewProc("GetShellWindow").Call()
                if shell!=0{return err}
                log.Print("NO_EXPLORER: testing Win32 menu without notification area")
              }
              return nil''')
        patch(src / "tray_windows.go", "last = v", """last = v
          tray.InspectIcon(assets.TrayIcon(v.trayState()))
          exercise(v,func(i int,s string,on bool){tray.Inspect(items[i],s,on)},
             func(i int){tray.Invoke(items[i])})""")
        exe = tmp / "FoxTunnel.exe"
    else:
        shutil.copyfile(FIXTURES / "probe_darwin.go", src / "probe_darwin.go")
        patch(src / "tray_darwin.go", "\n}\nfunc clicked", "\n inspectMenu(v)\n}\nfunc clicked")
        exe = tmp / "FoxTunnel.app/Contents/MacOS/FoxTunnel"
        exe.parent.mkdir(parents=True)
        import plistlib
        (exe.parents[1] / "Info.plist").write_bytes(plistlib.dumps(dict(
            CFBundleExecutable="FoxTunnel", CFBundleName="FoxTunnel",
            CFBundleIdentifier="local.foxtunnel.uitest", CFBundlePackageType="APPL",
            LSUIElement=True)))
    subprocess.run(["go", "build", "-trimpath", "-buildvcs=false", "-o", str(exe), "./cmd/foxtunnel"],
                   cwd=module, env=env, check=True)
    return exe
