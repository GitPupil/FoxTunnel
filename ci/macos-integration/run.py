"""Run only on fresh GitHub-hosted macOS runners, against a pinned release."""
import asyncio
import contextlib
import ctypes
import functools
import hashlib
import html
import json
import os
import platform
import plistlib
import secrets
import shutil
import signal
import socket
import subprocess
import sys
import tempfile
import time
import zipfile
from pathlib import Path

from playwright.async_api import async_playwright
from endpoints import Endpoint, HOST, LOCAL, reply

OUT = Path('results')
ZIP = 'FoxTunnel-macOS-Universal.zip'
SHA = 'f62c167370d222668e0502b73febd2c079b1b0ee465f03fd2fab18522188daad'
APP = Path.home() / 'Applications/FoxTunnel.app'
BIN = APP / 'Contents/MacOS/FoxTunnel'
ARCH = platform.machine()
rows = []
stage = 'Environment / 运行环境'


def record(label, status='PASS'):
    rows.append(dict(check=label, result=status))
    print(status, label, flush=True)
    with (OUT / 'events.log').open('a') as stream:
        print(status, label, file=stream)


def report():
    title = f'FoxTunnel v2.6.2 · macOS {platform.mac_ver()[0]} · {ARCH}'
    lines = [f'## {title}', '', '| Check / 检查 | Result / 结果 |', '|---|---|']
    body = ['<!doctype html><meta charset=utf-8><title>FoxTunnel</title>',
            '<style>body{font:16px/1.6 system-ui;max-width:960px;margin:4% auto;color:#173149}'
            'td{border-bottom:1px solid #ccd;padding:8px}table,img{width:100%}'
            'img{margin-top:18px}.PASS{color:teal}.FAIL{color:maroon}</style>',
            f'<h1>{title}</h1><table>']
    for item in rows:
        label, status = item['check'], item['result']
        lines.append(f'| {label} | {status} |')
        body.append(f'<tr><td>{html.escape(label)}</td><td class="{status}">{status}</td></tr>')
    note = ('Local SSH endpoints only. Native UI permissions and Gatekeeper are reported separately. '
            '仅使用本机 SSH 服务，系统弹窗权限和 Gatekeeper 结果单独列出。')
    body.extend(['</table>', f'<p>{note}</p>'])
    for file in sorted(OUT.glob('firefox-*.png')):
        body.append(f'<img src="{file.name}" alt="{file.stem}">')
    (OUT / 'report.html').write_text(''.join(body))
    (OUT / 'results.json').write_text(json.dumps(
        dict(title=title, sha256=SHA, checks=rows), ensure_ascii=False, indent=2))
    with open(os.environ['GITHUB_STEP_SUMMARY'], 'a') as stream:
        print('\n'.join(lines + ['', note]), file=stream)


def require(value, label):
    if not value:
        raise AssertionError(label)


def install(tmp, stack):
    global stage
    stage = 'Release checksum and bundle / 发布包校验'
    path = Path('release') / ZIP
    sums = (path.parent / 'FoxTunnel-SHA256SUMS.txt').read_text().splitlines()
    require(f'{SHA}  {ZIP}' in sums and hashlib.sha256(path.read_bytes()).hexdigest() == SHA, stage)
    with zipfile.ZipFile(path) as z:
        require(z.testzip() is None, stage)
        pac = Path('ui/FoxTunnel.pac').read_bytes().replace(b'\r\n',b'\n')
        require(pac.count(b':1080;')==1 and z.read('FoxTunnel.app/Contents/MacOS/FoxTunnel').count(pac)==2, 'embedded PAC mismatch')
    record(stage)
    stage = 'Install to ~/Applications, version and slices / 安装、版本与架构'
    subprocess.run(['ditto', '-x', '-k', path, tmp], check=True)
    src = tmp / 'FoxTunnel.app'
    require(not os.path.lexists(APP), 'existing installation')
    APP.parent.mkdir(exist_ok=True)
    APP.mkdir()
    stack.callback(shutil.rmtree, APP)
    subprocess.run(['ditto', src, APP], check=True)
    info = plistlib.loads((APP / 'Contents/Info.plist').read_bytes())
    require(info['CFBundleIdentifier'] == 'local.foxtunnel.desktop' and
            info['CFBundleShortVersionString'] == '2.6.2' and info['CFBundleVersion'] == '2620', stage)
    require(info.get('CFBundleIconFile') == 'FoxTunnel.icns' and
            (APP / 'Contents/Resources/FoxTunnel.icns').read_bytes() == Path('ui/icons/FoxTunnel.icns').read_bytes(), 'installed icon mismatch')
    require(os.access(BIN, os.X_OK) and BIN.read_bytes() == (src / 'Contents/MacOS/FoxTunnel').read_bytes(), stage)
    require(set(subprocess.check_output(['lipo', '-archs', BIN], text=True).split()) == {'arm64','x86_64'}, stage)
    record(stage)
    for name, cmd in [('Code signature / 签名校验', ['codesign', '--verify', '--deep', '--strict']),
                      ('Gatekeeper / 系统信任评估', ['spctl', '--assess', '--type', 'execute'])]:
        try:
            rc = subprocess.run([*cmd, APP], capture_output=True, timeout=30).returncode
            record(name, 'ACCEPTED' if rc == 0 else f'NOT ACCEPTED ({rc})')
        except subprocess.TimeoutExpired:
            record(name, 'TIMEOUT')
    return pac


def port():
    with socket.socket() as s:
        s.bind((LOCAL, 0))
        return s.getsockname()[1]


@contextlib.contextmanager
def host_file(tmp):
    # macOS OpenSSH uses the account home even with HOME overridden.
    path = Path.home() / '.ssh/known_hosts'
    path.parent.mkdir(mode=0o700, exist_ok=True)
    require(not path.is_symlink(), 'unsafe host file')
    old = path.read_bytes() if path.exists() else None
    def set_hosts(data):
        path.write_bytes((old or b'') + b'\n' + data)
        (tmp / '.ssh/known_hosts').write_bytes(data)
    (tmp / '.ssh').mkdir(mode=0o700)
    try:
        yield set_hosts
    finally:
        if old is None:
            path.unlink(missing_ok=True)
        else:
            path.write_bytes(old)


@contextlib.asynccontextmanager
async def process(args, env):
    p = await asyncio.create_subprocess_exec(*args, env=env, start_new_session=True,
        stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        yield p
    finally:
        with contextlib.suppress(ProcessLookupError):
            os.killpg(p.pid, signal.SIGTERM)
        try:
            await asyncio.wait_for(p.wait(), 5)
        except TimeoutError:
            with contextlib.suppress(ProcessLookupError):
                os.killpg(p.pid, signal.SIGKILL)
            await p.wait()


async def wait_for(test, seconds=25, proc=None):
    end = time.monotonic() + seconds
    while not test():
        if proc and proc.returncode is not None:
            raise RuntimeError(f'process exited {proc.returncode}')
        if time.monotonic() >= end:
            raise TimeoutError(stage)
        await asyncio.sleep(.15)


async def transfer(proxy, url, expected):
    p = await asyncio.create_subprocess_exec('/usr/bin/curl','-q','-fsS','--max-time','8',
        '--noproxy','','--proxy',f'socks5h://{LOCAL}:{proxy}', url,
        stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
    body, _ = await p.communicate()
    require(p.returncode == 0 and f'id="route">{expected}<'.encode() in body, stage)


@contextlib.asynccontextmanager
async def application(tmp, endpoint, proxy, count=1, use_dialog=False):
    cfg = tmp / 'Library/Application Support/FoxTunnel/connection.json'
    cfg.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    # Acknowledge the notice in the disposable profile without enabling third-party checks.
    (cfg.parent / 'privacy.json').write_text(json.dumps(dict(
        Version='2.6.0', Mode='off', Revision='integration')))
    key = tmp / 'identity'
    key.write_bytes(endpoint.user_key.export_private_key('openssh'))
    key.chmod(0o600)
    cfg.write_text(json.dumps(dict(Host=LOCAL, SSHPort=endpoint.port, Port=proxy, Tunnels=count,
        User='passtest' if use_dialog else 'keytest', Password=bool(use_dialog), Key='' if use_dialog else str(key))))
    async with process([BIN, '--connect'], dict(os.environ, HOME=str(tmp))) as p:
        yield p
    await wait_for(lambda: not endpoint.live, 10)


async def firefox_route(page, url, label, number):
    await page.goto(url + f'?n={number}', timeout=15000)
    require(await page.locator('#route').inner_text(timeout=5000) == label, stage)
    await page.screenshot(path=OUT / f'firefox-{number}.png')


async def password_check(tmp, endpoint, proxy, url):
    global stage
    stage = 'System OpenSSH password login and SOCKS5 / 系统 SSH 密码登录及转发'
    # Separate control. No shell access on the server, only our local HTTP destination.
    helper = tmp / 'askpass'
    helper.write_text('#!/bin/sh\necho "$FOX_TEST_VALUE"\n')
    helper.chmod(0o700)
    env = dict(os.environ, HOME=str(tmp), SSH_ASKPASS=str(helper), SSH_ASKPASS_REQUIRE='force',
               DISPLAY='foxtunnel', FOX_TEST_VALUE=endpoint.password)
    cmd = ['/usr/bin/ssh','-F','none','-NT','-D',f'{LOCAL}:{proxy}','-p',str(endpoint.port),
           '-o','StrictHostKeyChecking=yes','-o','ExitOnForwardFailure=yes',
           '-o','PreferredAuthentications=password','-o','NumberOfPasswordPrompts=1',
           '-o','PubkeyAuthentication=no',f'passtest@{LOCAL}']
    async with process(cmd, env) as p:
        await wait_for(lambda: len(endpoint.live)==1, proc=p)
        require(endpoint.logins[-1]=='passtest',stage)
        await asyncio.sleep(.4)
        await transfer(proxy, url, endpoint.label)
    await wait_for(lambda: not endpoint.live)
    record(stage)
    stage = 'FoxTunnel native password dialog / 原版密码弹窗登录'
    ax = ctypes.CDLL('/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices')
    if not ax.AXIsProcessTrusted():
        record(stage, 'SKIP · no Accessibility / 无辅助功能权限')
        return
    # Address only the named dialog of this test process. Never send global keystrokes.
    async with application(tmp, endpoint, proxy, use_dialog=True) as app:
        script = """
        set secretValue to system attribute "FOX_TEST_VALUE"
        tell application "System Events"
            repeat 40 times
                repeat with proc in (application processes whose name is "osascript")
                    if exists window "FoxTunnel - SSH" of proc then
                        tell window "FoxTunnel - SSH" of proc
                            set value of text field 1 to secretValue
                            click button "OK"
                        end tell
                        return
                    end if
                end repeat
                delay 0.25
            end repeat
            error "No dialog"
        end tell
        """
        result = await asyncio.to_thread(subprocess.run, ['/usr/bin/osascript','-e',script],
            env=dict(os.environ, FOX_TEST_VALUE=endpoint.password), capture_output=True,timeout=20)
        if result.returncode:
            record(stage, 'SKIP · dialog not controllable / 弹窗无法操作')
            return
        await wait_for(lambda: len(endpoint.live)==1,proc=app)
        require(endpoint.logins[-1]=='passtest',stage)
        await asyncio.sleep(.6)
        await transfer(proxy, url, endpoint.label)
    record(stage)


async def exercise(tmp, pac):
    global stage
    direct = await asyncio.start_server(functools.partial(reply,'DIRECT'),LOCAL,0)
    test_port = direct.sockets[0].getsockname()[1]
    url = f'http://{HOST}:{test_port}/'
    async with direct, Endpoint('SSH-A',test_port) as a, Endpoint('SSH-B',test_port,secrets.token_hex(16)) as b:
        proxy = port()
        with host_file(tmp) as set_hosts:
            stage = 'Reject mismatched host key / 拒绝错误主机密钥'
            set_hosts(a.trust(b.host_key))
            async with application(tmp,a,proxy) as app:
                await wait_for(lambda: a.attempts>0,proc=app)
                await asyncio.sleep(3)
                require(not a.logins and app.returncode is None, stage)
            record(stage)
            set_hosts(a.trust()+b.trust())
            stage = 'Firefox PAC / 浏览器代理规则'
            file = tmp / 'FoxTunnel.pac'
            file.write_bytes(pac.replace(b':1080;',f':{proxy};'.encode()))
            prefs = {'network.proxy.type':2,'network.proxy.autoconfig_url':file.as_uri(),
                     'network.proxy.failover_timeout':0,'network.proxy.socks_remote_dns':True,
                     'network.dns.localDomains':HOST,'network.trr.mode':5,'network.proxy.no_proxies_on':''}
            async with async_playwright() as pw:
                browser = await pw.firefox.launch(firefox_user_prefs=prefs)
                page = await browser.new_page(viewport={'width':920,'height':540})
                for n, endpoint, count in [(1,a,4),(3,b,1)]:
                    stage = f'{endpoint.label} · FoxTunnel key login × {count} / 原版密钥登录'
                    async with application(tmp,endpoint,proxy,count) as app:
                        await wait_for(lambda:len(endpoint.live)==count,proc=app)
                        require(endpoint.logins==['keytest']*count,stage)
                        await asyncio.sleep(.8)
                        record(stage)
                        stage = f'{endpoint.label} · SOCKS5 parallel transfers / 并发数据转发'
                        await asyncio.gather(*(transfer(proxy,url,endpoint.label) for _ in range(12)))
                        require(len(endpoint.routes)>=min(count,2),stage)
                        record(stage)
                        stage = f'Firefox → {endpoint.label} / 浏览器经代理访问'
                        await firefox_route(page,url,endpoint.label,n)
                        record(stage)
                    stage = f'Firefox DIRECT after {endpoint.label} / 关闭后恢复直连'
                    await firefox_route(page,url,'DIRECT',n+1)
                    record(stage)
                await browser.close()
            await password_check(tmp,b,proxy,url)


if __name__=='__main__':
    os.umask(0o077)
    OUT.mkdir(exist_ok=True)
    try:
        require(sys.platform=='darwin' and os.getenv('GITHUB_ACTIONS')=='true'
                and os.getenv('TARGET_ENV')=='github-hosted' and ARCH==sys.argv[1],stage)
        record(stage)
        with tempfile.TemporaryDirectory() as work, contextlib.ExitStack() as stack:
            tmp = Path(work)
            pac = install(tmp,stack)
            asyncio.run(exercise(tmp,pac))
        record('Removed temporary app and fixtures / 已清理应用和临时数据')
    except Exception as exc:
        record(stage, 'FAIL · '+type(exc).__name__)
        raise
    finally:
        report()
