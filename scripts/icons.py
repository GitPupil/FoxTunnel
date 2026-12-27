"""Render the project's SVG into Windows, Mac and status bar resources."""
from pathlib import Path
import struct
import resvg_py

ROOT = Path(__file__).resolve().parents[1]
LOGO = ROOT / "docs/images/foxtunnel.svg"
OUT = ROOT / "ui/icons"
SIZES = (16, 20, 24, 32, 40, 48, 64, 96, 128, 256)
# Each Retina slot has twice its nominal resolution.
MAC = {"icp4": 16, "icp5": 32, "icp6": 64, "ic07": 128, "ic08": 256,
       "ic09": 512, "ic10": 1024, "ic11": 32, "ic12": 64, "ic13": 256, "ic14": 512}
BADGES = {"off": "#aab7c6", "busy": "#ffb126", "on": "#20df88", "error": "#ff465b"}


def render(svg, size):
    return resvg_py.svg_to_bytes(svg_string=svg, width=size, height=size,
                                 skip_system_fonts=True)


def ico(images):
    offset = 6 + len(images) * 16
    header = struct.pack("<HHH", 0, 1, len(images))
    for size, png in images.items():
        header += struct.pack("<BBBBHHII", size % 256, size % 256, 0, 0, 1, 32, len(png), offset)
        offset += len(png)
    return header + b"".join(images.values())


def chunk(tag, data):
    return struct.pack(">4sI", tag.encode(), 8 + len(data)) + data


def generate():
    svg = LOGO.read_text(encoding="utf8")
    OUT.mkdir(exist_ok=True)
    (OUT / "FoxTunnel.ico").write_bytes(ico({n: render(svg, n) for n in SIZES}))
    mac = b"".join(chunk(tag, render(svg, size)) for tag, size in MAC.items())
    (OUT / "FoxTunnel.icns").write_bytes(chunk("icns", mac))
    for name, color in BADGES.items():
        badge = (f'<circle cx="130" cy="130" r="27" fill="{color}" '
                 'stroke="#0c1c32" stroke-width="8"/>')
        marked = svg.replace("</svg>", badge + "</svg>")
        (OUT / f"{name}.png").write_bytes(render(marked, 36))
        (OUT / f"{name}.ico").write_bytes(ico({n: render(marked, n) for n in SIZES[:7]}))


if __name__ == "__main__":
    generate()
