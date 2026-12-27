"""Run the manual UI suite. Only upload the dedicated report directory."""
import html
import json
import os
from pathlib import Path
import platform
import re
import socket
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
                logo = page.locator("h1 img.brand")
                expect(logo).to_be_visible()
                assert logo.evaluate("el => el.complete && el.naturalWidth > 0")
                assert page.locator('link[rel="icon"]').get_attribute("href") == logo.get_attribute("src")
            host = settings.locator('[name=host]')
            count = settings.locator('[name=tunnels]')
            cc = settings.locator('[name=cc]')
            lang = settings.locator("#ui-language")
            other = monitor.locator("#ui-language")
            button = settings.locator("#save")
            panel = settings.locator("#privacy")
            option = settings.locator("#ipMode")
            expect(panel).to_have_attribute("open", "")
            expect(option).to_have_value("off")
            for choice in ("manual", "auto", "off"):
                option.select_option(choice)
                settings.locator("#savePrivacy").click()
                expect(settings.locator("#privacySaved")).to_be_visible()
                expect(option).to_be_hidden()
                settings.reload()
                expect(option).to_have_value(choice)
                expect(option).to_be_hidden()
                panel.locator("summary").first.click()
            panel.locator("summary").first.click()
            details.append("PASS privacy notice, default off and three saved query modes")
            expect(settings.locator("#healthText")).to_contain_text("Firefox")
            settings.locator("#auth").select_option("password")
            expect(settings.locator("#keys")).to_be_hidden()
            expect(settings.locator("#passwordInfo")).to_be_visible()
            expect(settings.locator('input[type=password]')).to_have_count(0)
            settings.locator("#auth").select_option("key")
            expect(settings.locator("#key")).to_be_visible()
            settings.locator("#port").fill("1080")
            old_port = settings.locator("#port").input_value()
            settings.locator("#freePort").click()
            expect(settings.locator("#port")).not_to_have_value(old_port)
            host.fill("research.example.com")
            count.select_option("8")
            settings.locator(".usage summary").click()
            expect(settings.locator(".terms h3")).to_have_count(12)
            for code, suffix, title, online, source in [
                ("zh-CN", "zh", "保存设置", "在线", lang),
                ("en", "en", "Save settings", "Online", other)
            ]:
                source.select_option(code)
                for page in [settings, monitor]:
                    expect(page.locator("html")).to_have_attribute("lang", code)
                expect(settings.locator("#activeSave")).to_have_text(title)
                expect(monitor.locator("tbody tr")).to_have_count(4)
                expect(monitor.locator("tbody b").first).to_have_text(online)
                expect(monitor.locator("#Online")).to_have_text("3 / 4")
                expect(host).to_have_value("research.example.com")
                expect(count).to_have_value("8")
                expect(lang).to_have_value(code)
                expect(other).to_have_value(code)
                if suffix == "zh":
                    expect(settings.locator(".usage details")).to_have_attribute("open", "")
                    settings.locator(".usage summary").click()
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
            # An inactive server must never change the active host or Firefox.
            config_path = work / "profile/FoxTunnel/connection.json"
            old = json.loads(config_path.read_bytes())
            server = settings.locator("#serverList")
            name = settings.locator("#serverName")
            settings.locator("#addServer").click()
            expect(settings.locator("#firefox")).to_be_hidden()
            name.fill("Lab A")
            host.fill("lab.example.com")
            settings.locator("[name=user]").fill("researcher")
            settings.locator("#auth").select_option("password")
            count.select_option("8")
            cc.select_option("cubic")
            with settings.expect_navigation():
                button.click()
            expect(settings.locator("#serverMessage")).to_contain_text("Saved")
            expect(name).to_have_value("Lab A")
            book = json.loads(config_path.read_bytes())
            assert book["Host"] == old["Host"]
            assert book["Others"][0]["Password"] and not book["Others"][0]["Key"]
            name.fill("Research lab")
            with settings.expect_navigation():
                button.click()
            expect(name).to_have_value("Research lab")
            for mode, suffix in [("zh-CN", "zh"), ("en", "en")]:
                lang.select_option(mode)
                expect(settings.locator("html")).to_have_attribute("lang", mode)
                expect(name).to_have_value("Research lab")
                settings.evaluate("document.activeElement.blur()")
                settings.screenshot(path=OUT / f"servers-{suffix}.png", full_page=True)
            with settings.expect_navigation():
                settings.locator("#useServer").click()
            expect(settings.locator("#currentName")).to_have_text("Research lab")
            expect(host).to_have_value("lab.example.com")
            expect(count).to_have_value("8")
            expect(cc).to_have_value("cubic")
            assert json.loads(config_path.read_bytes())["Port"] == old["Port"]
            server.select_option(old["ID"])
            expect(host).to_have_value(old["Host"])
            expect(settings.locator("#auth")).to_have_value("key")
            with settings.expect_navigation():
                settings.locator("#useServer").click()
            server.select_option(label="Research lab")
            settings.once("dialog", lambda dialog: dialog.accept())
            with settings.expect_navigation():
                settings.locator("#deleteServer").click()
            expect(settings.locator("#serverMessage")).to_contain_text("removed")
            assert not json.loads(config_path.read_bytes()).get("Others")
            details.append("PASS server creation, rename, selection, shared port and deletion")
            # Simulate first launch only inside the disposable profile.
            config_path = work / "profile/FoxTunnel/connection.json"
            config_path.unlink()
            settings.goto(settings.url)
            expect(settings.locator("#guide")).to_be_visible()
            expect(settings.locator("#next")).to_be_disabled()
            expect(count).to_have_value("4")
            host.fill("demo.example.org")
            settings.screenshot(path=OUT / "wizard-en.png", full_page=True)
            settings.route("**/browse", lambda route: route.fulfill(json={
                "Status": "picked", "Path": "/demo/key with spaces"}))
            settings.locator("#browse").click()
            expect(settings.locator("#key")).to_have_value("/demo/key with spaces")
            settings.locator("#key").fill("")
            def check_request(route):
                approved = "token=test-only" in route.request.post_data
                route.fulfill(json={"Status": "ok"} if approved else {
                    "Status": "confirm", "Token": "test-only",
                    "Host": "demo.example.org", "Fingerprint": "SHA256:example"})
            settings.route("**/check", check_request)
            settings.locator("#check").click()
            expect(settings.locator("#fingerprint")).to_have_text("SHA256:example")
            lang.select_option("zh-CN")
            expect(settings.locator("#approve")).to_contain_text("指纹一致")
            settings.screenshot(path=OUT / "wizard-zh.png", full_page=True)
            settings.locator("#reject").click()
            expect(settings.locator("#trust")).to_be_hidden()
            assert not config_path.exists()
            settings.locator("#check").click()
            settings.locator("#approve").click()
            settings.locator("#next").click()
            expect(settings.locator("[name=mode]")).to_have_value("auto")
            settings.locator("#back").click()
            host.fill("another.example.org")
            expect(settings.locator("#next")).to_be_disabled()
            settings.locator("#check").click()
            settings.locator("#approve").click()
            settings.locator("#next").click()
            with settings.expect_navigation():
                button.click()
            expect(settings.locator("#guide")).to_be_hidden()
            expect(host).to_have_value("another.example.org")
            assert json.loads(config_path.read_bytes())["Tunnels"] == 4
            pac_file = next(work.rglob("FoxTunnel.pac"))
            saved = json.loads(config_path.read_bytes())
            with socket.socket() as occupied:
                occupied.bind(("127.0.0.1", saved["Port"]))
                occupied.listen()
                # Windows may still hold a read handle from the initial health check.
                for attempt in range(20):
                    try:
                        pac_file.unlink()
                        break
                    except PermissionError:
                        if attempt == 19:
                            raise
                        time.sleep(.05)
                settings.goto(settings.url)
                settings.locator("#repair").click()
                expect(settings.locator("#healthText")).to_contain_text("已修复")
                updated = json.loads(config_path.read_bytes())
                assert updated["Port"] != saved["Port"]
                assert f":{updated['Port']};" in pac_file.read_text()
            details.append("PASS local diagnostics, authentication choices, busy port and missing PAC repair")
            details.append("PASS first-run wizard with simulated picker and SSH responses")
            settings.locator("[name=mode]").select_option("strict")
            with settings.expect_navigation():
                button.click()
            expect(settings.locator("[name=profile] option:checked")).to_have_attribute("data-strict", "true")
            strict = pac_file.with_name("user.js").read_bytes()
            assert b"strict v1" in strict
            (work.parent / "strict.js").write_bytes(strict)
            lang.select_option("auto")
            expect(other).to_have_value("auto")
            assert not errors, errors
            browser.close()
    finally:
        proc.terminate()
        proc.wait(timeout=10)


def pac(root):
    env = os.environ.copy()
    env["STRICT_TEST_JS"] = str(root / "strict.js")
    if not env.get("FIREFOX_BIN"):
        from playwright.sync_api import sync_playwright
        with sync_playwright() as pw:
            env["FIREFOX_BIN"] = pw.firefox.executable_path
    subprocess.run([sys.executable, "ci/ui/test_switch.py"], cwd=ROOT, env=env, check=True, timeout=140)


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
    for name in ("settings-zh", "settings-en", "monitor-zh", "monitor-en", "wizard-en", "wizard-zh", "servers-en", "servers-zh"):
        (OUT / (name+".png")).unlink(missing_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        exe = build(root)
        for name, test in [("Native menu / 原生菜单", lambda: native(exe, root / "native")),
                           ("Settings and monitor / 设置与监控", lambda: browser_test(exe, root / "web")),
                           ("Firefox PAC / 自动切换与禁止直连回退", lambda: pac(root))]:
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
