"""Disposable SSH endpoints. No shell, filesystem access or arbitrary forwarding."""
import asyncio
import functools
import secrets

import asyncssh

LOCAL = '127.0.0.1'
HOST = 'foxtunnel.test'


async def reply(label, reader, writer):
    try:
        await asyncio.wait_for(reader.readuntil(b'\r\n\r\n'), 8)
        body = f"""<!doctype html><meta charset=utf-8><title>FoxTunnel · {label}</title>
<style>body{{margin:10%;background:#f3f6fa;color:#163047;font:24px system-ui}}
main{{background:white;border-radius:18px;padding:40px}}strong{{color:#006e61}}
h1{{font-size:46px;margin:28px 0}}</style>
<main><strong>FoxTunnel · v2.5.0-rc.3</strong>
<h1 id="route">{label}</h1>Firefox · Route observed / 实际访问路径</main>""".encode()
        writer.write(f"HTTP/1.1 200 OK\r\nContent-Type: text/html; charset=utf-8\r\n"
                     f"Cache-Control: no-store\r\nConnection: close\r\n"
                     f"Content-Length: {len(body)}\r\n\r\n".encode() + body)
        await writer.drain()
    except (OSError, asyncio.IncompleteReadError, TimeoutError):
        pass
    finally:
        writer.close()


class Session(asyncssh.SSHServer):
    def __init__(self, endpoint):
        self.ep = endpoint

    def connection_made(self, conn):
        self.conn = conn
        self.ep.attempts += 1

    def begin_auth(self, username):
        return True

    def public_key_auth_supported(self):
        return True

    def validate_public_key(self, username, key):
        return username == 'keytest' and key == self.ep.user_key.convert_to_public()

    def password_auth_supported(self):
        return self.ep.password is not None

    def validate_password(self, username, password):
        return username == 'passtest' and self.ep.password is not None and secrets.compare_digest(
            password.encode(), self.ep.password.encode())

    def auth_completed(self):
        self.ep.live.add(self)
        self.ep.logins.append(self.conn.get_extra_info('username'))

    def connection_lost(self, exc):
        self.ep.live.discard(self)

    def connection_requested(self, dest_host, dest_port, orig_host, orig_port):
        if dest_host != HOST or dest_port != self.ep.test_port:
            return False
        self.ep.routes.add(self)
        return self.conn.forward_connection(LOCAL, self.ep.backend_port)


class Endpoint:
    def __init__(self, label, test_port, password=None):
        self.label = label
        self.test_port = test_port
        self.password = password
        self.user_key = asyncssh.generate_private_key('ssh-ed25519')
        self.host_key = asyncssh.generate_private_key('ssh-ed25519')
        self.live = set()
        self.routes = set()
        self.logins = []
        self.attempts = 0

    async def __aenter__(self):
        self.web = await asyncio.start_server(functools.partial(reply, self.label), LOCAL, 0)
        self.backend_port = self.web.sockets[0].getsockname()[1]
        self.ssh = await asyncssh.create_server(lambda: Session(self), LOCAL, 0,
                                                server_host_keys=[self.host_key],
                                                kbdint_auth=False, config=None)
        self.port = self.ssh.get_port()
        return self

    def trust(self, key=None):
        return f'[{LOCAL}]:{self.port} '.encode() + (key or self.host_key).export_public_key()

    async def __aexit__(self, *args):
        self.ssh.close()
        self.web.close()
        for session in list(self.live):
            session.conn.close()
        await self.ssh.wait_closed()
        await self.web.wait_closed()
