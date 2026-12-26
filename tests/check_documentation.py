"""Check offline localized documentation, media and relative links."""
import json
import re
from pathlib import Path
from html.parser import HTMLParser
from urllib.parse import urlsplit, unquote
import xml.etree.ElementTree as ET

root = Path(__file__).resolve().parents[1]
catalog = json.loads((root / "docs/licenses/catalog.json").read_text(encoding="utf-8"))
assert len(catalog) == 26 and len({row["code"] for row in catalog}) == 26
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

for item in catalog:
    code = item["code"]
    md = root / "docs/licenses" / f"{code}.md"
    page = root / "website/languages" / f"{code}.html"
    assert md.exists() and page.exists()
    parser = Links(page)
    parser.feed(page.read_text(encoding="utf-8"))
    assert parser.lang == code
    assert "../mitcrl-license-draft.txt" in parser.links
    assert item["title"] in md.read_text(encoding="utf-8")
    assert item["title"] in page.read_text(encoding="utf-8")
    if code == "ar":
        assert 'dir="rtl"' in page.read_text(encoding="utf-8")

for code in ("hr","de","es","fr","it","pt"):
    full = root / "docs/licenses" / f"{code}-full-draft.md"
    page = root / "website/languages" / f"{code}-full-draft.html"
    assert len(re.findall(r"^## [1-9]\.",full.read_text(encoding="utf-8"),re.M)) == 9
    assert page.exists()

index = root / "website/languages/index.html"
parser = Links(index)
parser.feed(index.read_text(encoding="utf-8"))
assert all(row["code"] + ".html" in parser.links for row in catalog)

for path in [root / "README.md",root / "README.hr.md",root / "LICENSING.md",root / "ROADMAP.md",*sorted((root / "docs").rglob("*.md"))]:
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

print(f"PASS {len(catalog)} localized guides, offline pages, RTL, SVG XML and {checked} local link checks")
