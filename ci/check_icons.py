"""Check the generated assets and (optionally) the actual distribution archives."""
import argparse
import ctypes
from pathlib import Path
import plistlib
import struct
import sys
import zipfile

ICONS = Path(__file__).resolve().parents[1] / "ui/icons"
STATES = ("off", "busy", "on", "error")


def require(ok, msg):
    if not ok:
        raise ValueError(msg)


def check_png(data, size):
    require(data.startswith(b"\x89PNG\r\n\x1a\n") and
            struct.unpack_from(">II", data, 16) == (size, size), f"Invalid {size}px PNG")


def ico(name, expected):
    data = (ICONS / name).read_bytes()
    require(struct.unpack_from("<HHH", data) == (0, 1, len(expected)), name)
    for i, n in enumerate(expected):
        w, h, _, _, planes, bits, length, offset = struct.unpack_from("<BBBBHHII", data, 6 + 16*i)
        require((w or 256, h or 256, planes, bits) == (n, n, 1, 32), name)
        png = data[offset:offset + length]
        require(len(png) == length, name)
        check_png(png, n)
        yield png


def check_mac(data):
    require(struct.unpack_from(">4sI", data) == (b"icns", len(data)), "ICNS header")
    slots = {b"icp4":16, b"icp5":32, b"icp6":64, b"ic07":128, b"ic08":256,
             b"ic09":512, b"ic10":1024, b"ic11":32, b"ic12":64, b"ic13":256, b"ic14":512}
    i = 8
    while i < len(data):
        tag, size = struct.unpack_from(">4sI", data, i)
        require(tag in slots and size > 8 and i + size <= len(data), "Invalid ICNS slot")
        check_png(data[i+8:i+size], slots.pop(tag))
        i += size
    require(not slots, "Missing ICNS sizes")


def check_windows_shell(path):
    # Extract the first icon exactly as a shortcut with icon index 0 would.
    large, small = ctypes.c_void_p(), ctypes.c_void_p()
    count = ctypes.windll.shell32.ExtractIconExW(str(path.resolve()), 0,
                                                ctypes.byref(large), ctypes.byref(small), 1)
    try:
        require(count in (1, 2) and large.value and small.value, f"Shell cannot extract {path}")
    finally:
        for handle in (large, small):
            if handle.value:
                ctypes.windll.user32.DestroyIcon(handle)


def main(dist):
    sizes = (16, 20, 24, 32, 40, 48, 64, 96, 128, 256)
    frames = list(ico("FoxTunnel.ico", sizes))
    mac = (ICONS / "FoxTunnel.icns").read_bytes()
    check_mac(mac)
    badges = []
    for state in STATES:
        png = (ICONS / (state + ".png")).read_bytes()
        check_png(png, 36)
        badges.append(png)
        if sys.platform == "win32":
            check_windows_shell(ICONS / (state + ".ico"))
    require(len(set(badges)) == 4, "Duplicate Mac status icons")
    trays = [list(ico(s + ".ico", sizes[:7])) for s in STATES]
    for variants in zip(*trays):
        require(len(set(variants)) == 4, "Duplicate Windows status icons")
    print("PASS Windows ICO, Retina ICNS and four distinct tray states")
    if dist is None:
        return
    with zipfile.ZipFile(dist / "FoxTunnel-Windows-x64.zip") as z:
        exe = z.read("FoxTunnel.exe")
        require(exe == (dist / "FoxTunnel.exe").read_bytes(), "Wrong packaged executable")
        require(all(png in exe for png in frames), "Missing application icon in EXE")
        require(all((ICONS / (s + ".ico")).read_bytes() in exe for s in STATES), "Windows tray")
        if sys.platform == "win32":
            check_windows_shell(dist / "FoxTunnel.exe")
    with zipfile.ZipFile(dist / "FoxTunnel-macOS-Universal.zip") as z:
        base = "FoxTunnel.app/Contents/"
        info = plistlib.loads(z.read(base + "Info.plist"))
        require(info.get("CFBundleIconFile") == "FoxTunnel.icns", "Info.plist icon")
        require(z.read(base + "Resources/FoxTunnel.icns") == mac, "Bundled ICNS mismatch")
        fat = z.read(base + "MacOS/FoxTunnel")
        require(struct.unpack_from(">II", fat) == (0xcafebabe, 2), "Universal header")
        for i in range(2):
            offset, size = struct.unpack_from(">II", fat, 16 + 20*i)
            binary = fat[offset:offset + size]
            require(all(png in binary for png in badges), f"Mac tray missing in slice {i}")
    print("PASS Windows EXE and macOS Universal archives")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--dist", type=Path)
    main(parser.parse_args().dist)
