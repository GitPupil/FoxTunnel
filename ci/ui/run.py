"""Run the manual UI suite. Only upload the dedicated report directory."""
import html
import json
import os
from pathlib import Path
import platform
import re
import subprocess
import sys
import tempfile
import time
import traceback
from build_fixture import ROOT, build

OUT = ROOT / "dist" / "ui-report"
results = []
details = []


def native(exe, work):
    result = subprocess.run([exe, "native", work], capture_output=True, timeout=45)
    log = (result.stdout + result.stderr).decode("utf8", "replace")
    print(log)
    details.extend(line for line in log.splitlines() if line.startswith("PASS "))
    if "NO_EXPLORER" in log:
        details.append("No Explorer desktop. Win32 menu tested without a visible tray icon.")
    result.check_returncode()
    for step in ["native menu EN", "native menu ZH", "start 4 local workers",
                 "language while connected", "stop and quit"]:
        assert "PASS " + step in log, step
    assert (work / "profile/FoxTunnel/language.txt").read_text().strip() == "en"


def address(proc, work, name):
    target = work / (name + ".url")
    for _ in range(150):
        if proc.poll() is not None:
            raise RuntimeError("Web fixture exited early")
        if target.exists():
            url = target.read_text()
            assert re.fullmatch(r"http://127\.0\.0\.1:\d+/[A-Za-z0-9_-]+", url)
            return url
        time.sleep(.1)
    raise TimeoutError(name)


def browser_test(exe, work):
    from playwright.sync_api import sync_playwright, expect
    proc = subprocess.Popen([exe, "web", work])
    try:
        with sync_playwright() as pw:
            if os.environ.get("UI_LOCAL_CHROME") == "1":
                browser = pw.chromium.launch(channel="chrome")
            else:
                browser = pw.firefox.launch()
            ctx = browser.new_context(viewport={"width": 1120, "height": 800})
            ctx.route("**/*", lambda r: r.continue_() if r.request.url.startswith(
                "http://127.0.0.1:") else r.abort())
            settings, monitor = ctx.new_page(), ctx.new_page()
            errors = []
            for page, name in [(settings, "settings"), (monitor, "monitor")]:
                page.on("pageerror", lambda err: errors.append(str(err)))
                page.goto(address(proc, work, name))
            host = settings.locator('[name=host]')
            count = settings.locator('[name=tunnels]')
            cc = settings.locator('[name=cc]')
            lang = settings.locator("#ui-language")
            other = monitor.locator("#ui-language")
            button = settings.locator("button")
            host.fill("research.example.com")
            count.select_option("8")
            settings.locator("summary").click()
            expect(settings.locator(".terms h3")).to_have_count(12)
            for code, suffix, title, online, source in [
                ("zh-CN", "zh", "保存设置", "在线", lang),
                ("en", "en", "Save settings", "Online", other)
            ]:
                source.select_option(code)
                for page in [settings, monitor]:
                    expect(page.locator("html")).to_have_attribute("lang", code)
                expect(button).to_have_text(title)
                expect(monitor.locator("tbody tr")).to_have_count(4)
                expect(monitor.locator("tbody b").first).to_have_text(online)
                expect(monitor.locator("#Online")).to_have_text("3 / 4")
                expect(host).to_have_value("research.example.com")
                expect(count).to_have_value("8")
                expect(lang).to_have_value(code)
                expect(other).to_have_value(code)
                if suffix == "zh":
                    expect(settings.locator("details")).to_have_attribute("open", "")
                    settings.locator("summary").click()
                for page, name in [(settings, "settings"), (monitor, "monitor")]:
                    page.evaluate("document.activeElement.blur()")
                    page.evaluate("document.fonts.ready")
                    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
                    page.screenshot(path=OUT / f"{name}-{suffix}.png", full_page=True)
                details.append(f"PASS {code} synchronization, labels, form preservation and layout")
            for tunnels, algorithm in [("1", ""), ("4", "cubic"), ("8", "bbr"), ("16", "")]:
                count.select_option(tunnels)
                cc.select_option(algorithm)
                with settings.expect_navigation():
                    button.click()
                expect(settings.locator("aside")).to_contain_text("Settings saved")
                expect(count).to_have_value(tunnels)
                expect(cc).to_have_value(algorithm)
                config = json.loads((work / "profile/FoxTunnel/connection.json").read_bytes())
                assert config["Tunnels"] == int(tunnels) and config.get("CC", "") == algorithm
            details.append("PASS saved 1/4/8/16 tunnels and default/CUBIC/BBR without remote changes")
            lang.select_option("auto")
            expect(other).to_have_value("auto")
            assert not errors, errors
            browser.close()
    finally:
        proc.terminate()
        proc.wait(timeout=10)


def pac():
    env = os.environ.copy()
    if not env.get("FIREFOX_BIN"):
        from playwright.sync_api import sync_playwright
        with sync_playwright() as pw:
            env["FIREFOX_BIN"] = pw.firefox.executable_path
    subprocess.run([sys.executable, "test_switch.py"], cwd=ROOT, env=env, check=True, timeout=85)


def report():
    OUT.mkdir(parents=True, exist_ok=True)
    system = f"{platform.system()} {platform.machine()} · {os.getenv('GITHUB_SHA','local')[:8]}"
    body = [f"# FoxTunnel · {system}", "", "| Check / 检查 | Result / 结果 |", "|---|---|"]
    rows = []
    for name, status in results:
        body.append(f"| {name} | {status} |")
        rows.append(f'<tr><td>{name}</td><td class="{status}">{status}</td></tr>')
    if os.getenv("GITHUB_STEP_SUMMARY"):
        with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf8") as f:
            f.write("\n".join(body)+"\n")
    figures = "".join(f'<figure><figcaption>{p.stem}</figcaption><a href="{p.name}"><img src="{p.name}"></a></figure>'
                      for p in sorted(OUT.glob("*.png")))
    doc = """<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
    <title>FoxTunnel · UI checks</title><style>body{max-width:1100px;margin:4% auto;padding:0 3%;font:16px/1.6 system-ui;color:#172e49}
    table{border-collapse:collapse;width:100%}td{border-bottom:1px solid #c6d6df;padding:10px}.PASS{color:#006c54}.FAIL{color:#ab3520}
    section{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(400px,100%),1fr));gap:18px}
    img{width:100%;border:1px solid #dae3ea}figure{margin:0}figcaption{padding:10px 0;font-weight:bold}</style>"""
    doc += f"<h1>FoxTunnel · UI checks / 界面测试</h1><p>{html.escape(system)}</p><table>{''.join(rows)}</table>"
    doc += "<p>Test build · Native menu commands, simulated tunnels, browser screenshots. 测试构建，原生菜单命令、模拟隧道与浏览器截图。</p>"
    doc += "<ul>"+"".join(f"<li>{html.escape(d)}</li>" for d in details)+"</ul>"
    (OUT / "test-report.html").write_text(doc+f"<section>{figures}</section></html>", encoding="utf8")
    (OUT / "results.json").write_text(json.dumps(dict(results), ensure_ascii=False, indent=2),encoding="utf8")


def run():
    OUT.mkdir(parents=True, exist_ok=True)
    for name in ("settings-zh", "settings-en", "monitor-zh", "monitor-en"):
        (OUT / (name+".png")).unlink(missing_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        exe = build(root)
        for name, test in [("Native menu / 原生菜单", lambda: native(exe, root / "native")),
                           ("Settings and monitor / 设置与监控", lambda: browser_test(exe, root / "web")),
                           ("Firefox PAC / 自动切换", pac)]:
            try:
                test()
                status = "PASS"
            except Exception as exc:
                traceback.print_exc()
                status = "FAIL"
                details.append(name+" · "+type(exc).__name__)
            print(name,status,flush=True)
            results.append((name,status))


if __name__ == "__main__":
    try:
        run()
    except Exception:
        traceback.print_exc()
        results.append(("Fixture build / 测试构建","FAIL"))
    finally:
        report()
    sys.exit(int(any(s != "PASS" for _,s in results)))
