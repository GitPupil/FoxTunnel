"""Only for disposable GitHub-hosted runners."""
import asyncio
import json
import os
from pathlib import Path
import secrets
import socket
import subprocess
import sys
import tempfile

import asyncssh

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / 'macos-integration'))
from endpoints import Endpoint, LOCAL


async def run(tmp, ep, known, original, duration):
    exe = tmp / 'test.exe'
    subprocess.run(['go', 'test', '-c', '-tags=ssh_integration', '-o', exe, './internal/app'], check=True)
    key = tmp / 'key'
    # Use the system client to create an identity with native file permissions.
    keygen = str(Path(os.environ['SystemRoot']) / 'System32/OpenSSH/ssh-keygen.exe') if os.name == 'nt' else '/usr/bin/ssh-keygen'
    subprocess.run([keygen, '-q', '-t', 'ed25519', '-N', '', '-C', 'fixture', '-f', key], check=True)
    ep.user_key = asyncssh.read_private_key(key)
    subprocess.run([keygen, '-y', '-f', key], check=True, stdout=subprocess.DEVNULL)
    for mode in ('reject', 'password', 'pool'):
        with socket.socket() as sock:
            sock.bind((LOCAL, 0))
            port = sock.getsockname()[1]
        cfg = dict(Host=LOCAL, User='keytest', SSHPort=ep.port, Key=str(key), Port=port, Tunnels=4)
        (tmp / 'connection.json').write_text(json.dumps(cfg))
        known.write_bytes((original or b'') + b'\n' + ep.trust(ep.user_key if mode == 'reject' else ep.host_key))
        ep.logins.clear()
        ep.routes.clear()
        attempts = ep.attempts
        env = dict(os.environ, FOX_TEST_HOME=str(tmp), FOX_TEST_CASE=mode)
        print('Case:', mode, flush=True)
        proc = await asyncio.create_subprocess_exec(
            exe, '-test.v', '-test.run=^TestHostedSSH$', '-test.timeout=70m', env=env, stdin=asyncio.subprocess.PIPE)
        try:
            payload = ep.password.encode() if mode == 'password' else b''
            await asyncio.wait_for(proc.communicate(payload), 120 + (duration if mode == 'pool' else 0))
            result = proc.returncode
        finally:
            if proc.returncode is None:
                proc.kill()
                await proc.wait()
        if result or ep.attempts <= attempts:
            raise RuntimeError(f'{mode} failed or no SSH handshake')
        for _ in range(100):
            if not ep.live:
                break
            await asyncio.sleep(.1)
        if ep.live:
            raise RuntimeError('Leaked SSH sessions')
        if mode == 'reject' and ep.logins:
            raise RuntimeError('Host mismatch accepted')
        if mode == 'password' and (ep.logins != ['passtest'] or not ep.routes):
            raise RuntimeError('Password forwarding not confirmed')
        if mode == 'pool':
            metrics = json.loads(Path('ssh-metrics.json').read_text())
            if ep.logins != ['keytest'] * (4 + metrics['recoveries']) or len(ep.routes) < 2:
                raise RuntimeError('Parallel key sessions not confirmed')
            with open(os.environ['GITHUB_STEP_SUMMARY'], 'a', encoding='utf8') as report:
                print('### SSH · ' + sys.platform, file=report)
                print('Host key rejection, password and key authentication, SOCKS5 and cleanup passed.\n', file=report)
                for k, v in metrics.items():
                    print(f'- {k} = {v}', file=report)
        print('PASS', mode, 'authenticated sessions', len(ep.logins), flush=True)


async def main():
    if os.getenv('TARGET_ENV') != 'github-hosted' or os.getenv('GITHUB_ACTIONS') != 'true':
        raise RuntimeError('Hosted runners only')
    seconds = int(os.environ['FOX_TEST_SECONDS'])
    if seconds not in (0, 600, 3600):
        raise ValueError('Invalid duration')
    with tempfile.TemporaryDirectory() as work:
        known = Path.home() / '.ssh/known_hosts'
        known.parent.mkdir(mode=0o700, exist_ok=True)
        if known.is_symlink():
            raise RuntimeError('Unexpected symlink')
        original = known.read_bytes() if known.exists() else None
        async with Endpoint('SSH-LOCAL', 18080, secrets.token_hex(24)) as ep:
            try:
                await run(Path(work), ep, known, original, seconds)
            finally:
                if original is None:
                    known.unlink(missing_ok=True)
                else:
                    known.write_bytes(original)


if __name__ == '__main__':
    asyncio.run(main())
