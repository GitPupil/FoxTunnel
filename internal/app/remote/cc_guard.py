# Runs in memory over a dedicated SSH channel. No configuration files.
import os, select, signal, socket, subprocess, sys, time
from pathlib import Path

target = sys.argv[1]
assert target in ("cubic", "bbr")
setting = Path("/proc/sys/net/ipv4/tcp_congestion_control")
module = Path("/sys/module/tcp_" + target)
lock = socket.socket(socket.AF_UNIX)
try:
    lock.bind("\0foxtunnel-tcp-cc-v1")
except OSError:
    print("BUSY")
    sys.exit(1)
original = setting.read_text().strip()
loaded = changed = False

def stop(*args):
    raise SystemExit

def set_algo(name):
    setting.write_text(name + "\n")
    if setting.read_text().strip() != name:
        raise RuntimeError("algorithm mismatch")

def restore():
    global changed
    if changed:
        if setting.read_text().strip() != target:
            changed = False
            raise RuntimeError("external change")
        set_algo(original)
        changed = False

def run():
    global loaded, changed
    if not os.access(setting, os.W_OK) and original != target:
        print("DENIED")
        return
    if target not in Path("/proc/sys/net/ipv4/tcp_available_congestion_control").read_text().split():
        if module.exists():
            print("UNAVAILABLE")
            return
        subprocess.run(["modprobe", "tcp_" + target], check=True, timeout=5)
        loaded = True
    print("READY")
    # A continuous stream of failed/retried handshakes must not keep
    # the global default changed indefinitely, even with healthy pings.
    deadline = None
    while True:
        remaining = 40 if deadline is None else deadline - time.monotonic()
        if remaining <= 0 or not select.select([sys.stdin], [], [], remaining)[0]:
            return
        op = sys.stdin.readline().strip()
        if op == "open":
            if setting.read_text().strip() != original:
                print("CONFLICT")
                return
            if original != target:
                deadline = time.monotonic() + 35
                changed = True
                set_algo(target)
        elif op == "restore":
            restore()
            deadline = None
        elif op != "ping":
            return
        print("OK")

for sig in (signal.SIGHUP, signal.SIGTERM, signal.SIGINT):
    signal.signal(sig, stop)
try:
    run()
finally:
    for sig in (signal.SIGHUP, signal.SIGTERM, signal.SIGINT):
        signal.signal(sig, signal.SIG_IGN)
    restore()
    if loaded:
        for _ in range(12):
            if not module.exists():
                break
            if subprocess.run(["rmmod", "tcp_" + target], timeout=3).returncode == 0:
                break
            time.sleep(.5)
        else:
            print("INUSE")
            sys.exit(1)
    print("CLOSED")
