"""Check offline localized documentation, media and relative links."""
import re
from pathlib import Path
from html.parser import HTMLParser
from urllib.parse import urlsplit, unquote
import xml.etree.ElementTree as ET

root = Path(__file__).resolve().parents[1]
checked = 0

def check(source, target):
    global checked
    url = urlsplit(target)
    if url.scheme or url.netloc or not url.path:
        return
    path = (source.parent / unquote(url.path)).resolve()
    assert path.is_relative_to(root), (source, target)
    assert path.exists(), (source, target)
    checked += 1

class Links(HTMLParser):
    def __init__(self, path):
        super().__init__()
        self.path = path
        self.links = []
        self.lang = None
    def handle_starttag(self, tag, attrs):
        info = dict(attrs)
        if tag == "html":
            self.lang = info.get("lang")
        for key in ("href", "src"):
            if key in info and info[key]:
                self.links.append(info[key])
                check(self.path, info[key])

for path in [*root.glob("*.md"),*sorted((root / "docs").rglob("*.md")),*sorted((root / "branding").rglob("*.md")),*sorted((root / "licenses").rglob("*.md"))]:
    source = path.read_text(encoding="utf-8")
    for link in re.findall(r"\[[^\]\n]+\]\(([^\s)]+)\)",source):
        check(path,link)
    parser = Links(path)
    parser.feed(source)

for path in (root / "branding").rglob("*.svg"):
    ET.parse(path)

for page in (root / "website").rglob("*.html"):
    parser = Links(page)
    parser.feed(page.read_text(encoding="utf-8"))

print(f"PASS offline pages, SVG XML and {checked} local link checks")
