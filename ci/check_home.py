"""Validate both landing pages and the resources referenced by the packaged docs."""
from pathlib import Path
import re
import xml.etree.ElementTree as ET

ROOT = Path(__file__).resolve().parents[1]


def require(condition, message):
    if not condition:
        raise ValueError(message)


def validate_links(doc):
    text = doc.read_text(encoding='utf8')
    targets = re.findall(r'\]\(([^)]+)\)|(?:src|href)="([^"]+)"', text)
    for markdown, html in targets:
        href = markdown or html
        if href.startswith('https://'):
            continue
        path, _, anchor = href.partition('#')
        target = (doc.parent / path).resolve() if path else doc
        require(target.is_relative_to(ROOT) and target.is_file(), f'{doc.name}: {href}')
        if anchor:
            titles = re.findall(r'^#+ (.+)$', target.read_text(encoding='utf8'), re.M)
            slugs = [re.sub(r'[^\w -]', '', t.lower()).replace(' ', '-') for t in titles]
            require(anchor in slugs, f'Missing heading: {href}')
    print(f'PASS {doc.name} ({len(targets)} references)')
    return text


for doc, lang in [('README.md', 'zh'), ('README.en.md', 'en')]:
    page = validate_links(ROOT / doc)
    image = f'docs/images/demo-{lang}.gif'
    for item in [image, 'foxtunnel.svg', 'ROADMAP.md', 'SECURITY.md', 'LICENSE',
                 'FoxTunnel-Windows-x64.zip', 'FoxTunnel-macOS-Universal.zip',
                 'FoxTunnel-SHA256SUMS.txt', 'build.yml/badge.svg', 'codeql.yml/badge.svg']:
        require(item in page, f'{doc} missing {item}')
    gif = (ROOT / image).read_bytes()
    require(gif.startswith(b'GIF89a') and gif.endswith(b';') and
            gif.count(b'\x21\xf9\x04') >= 4 and len(gif) < 2_000_000, image)
for path in ['ROADMAP.md', 'CONTRIBUTING.md', 'SECURITY.md', 'ci/ssh/README.md']:
    validate_links(ROOT / path)
svg = ET.parse(ROOT / 'docs/images/foxtunnel.svg').getroot()
require(svg.tag == '{http://www.w3.org/2000/svg}svg', 'Invalid logo')
print('PASS logo and both animated demos')
