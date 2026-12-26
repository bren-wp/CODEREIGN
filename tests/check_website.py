"""Validate the configured official web origin and reproducible static archive."""
from pathlib import Path
from html.parser import HTMLParser
import importlib.util
import sys
sys.dont_write_bytecode=True
import json
import tempfile
import zipfile
import xml.etree.ElementTree as ET

root = Path(__file__).resolve().parents[1]
site = root / "website"
origin = "https://mitcrl.com"
assert (site / "CNAME").read_text().strip() == "mitcrl.com"
assert not list(site.rglob("*.json"))
assert (root/"internal/legacy-web/MITCRL-POLICY.json").read_bytes()==(root/"MITCRL-POLICY.json").read_bytes()
assert (site / "mitcrl-license-draft.txt").read_bytes() == (root / "LICENSE-MITCRL").read_bytes()
assert (site/"mitcrl-noai-standalone-draft.txt").read_bytes()==(root/"licenses/drafts/MITCRL-NoAI-STANDALONE-1.0-draft-1.txt").read_bytes()
assert b"non-operative consultation proposal" in (site/"mitcrl-noai-standalone-draft.txt").read_bytes()
assert f"Sitemap: {origin}/sitemap.xml" in (site / "robots.txt").read_text()

class Metadata(HTMLParser):
    def __init__(self):
        super().__init__()
        self.canonical=[]
        self.alternates={}
        self.og=[]
    def handle_starttag(self, tag, attrs):
        d=dict(attrs)
        if tag=="link" and d.get("rel")=="canonical":self.canonical.append(d.get("href"))
        if tag=="link" and d.get("rel")=="alternate" and d.get("hreflang"):
            assert d["hreflang"] not in self.alternates
            self.alternates[d["hreflang"]]=d.get("href")
        if tag=="meta" and d.get("property")=="og:url":self.og.append(d.get("content"))

class LicenseText(HTMLParser):
    def __init__(self):
        super().__init__();self.inside=False;self.text=""
    def handle_starttag(self,tag,attrs):
        if tag=="pre" and dict(attrs).get("id")=="canonical-license":self.inside=True
    def handle_endtag(self,tag):
        if tag=="pre":self.inside=False
    def handle_data(self,data):
        if self.inside:self.text+=data

reader=LicenseText();reader.feed((site/"license.html").read_text(encoding="utf-8"))
assert reader.text==(root/"LICENSE-MITCRL").read_text(encoding="utf-8")
for version in (root/"versions").glob("MITCRL-1.0-draft-*"):
    assert (site/"versions"/(version.name+".txt")).read_bytes()==(version/"LICENSE").read_bytes()
for name in ("license","guide","compare","adoption","faq","verify","projects","about","privacy","terms","contact"):
    assert (site/(name+".html")).exists()

catalog=json.loads((root / "docs/licenses/catalog.json").read_text(encoding="utf-8"))
codes={r["code"] for r in catalog}
locations=set()
for p in site.rglob("*.html"):
    relative=p.relative_to(site).as_posix()
    expected=origin+("/" if relative=="index.html" else "/"+relative)
    parser=Metadata()
    parser.feed(p.read_text(encoding="utf-8"))
    assert parser.canonical==[expected] and parser.og==[expected], relative
    if p.parent.name=="languages" and p.stem in codes:
        assert set(parser.alternates)==codes|{"x-default"}
        assert all(parser.alternates[c]==f"{origin}/languages/{c}.html" for c in codes)
        assert parser.alternates["x-default"]==f"{origin}/languages/en.html"
    locations.add(expected)
ns={"s":"http://www.sitemaps.org/schemas/sitemap/0.9"}
actual=[e.text for e in ET.parse(site/"sitemap.xml").findall("s:url/s:loc",ns)]
assert len(actual)==len(set(actual)) and set(actual)==locations

spec=importlib.util.spec_from_file_location("package_website",root/"scripts/package_website.py")
m=importlib.util.module_from_spec(spec)
assert spec.loader
spec.loader.exec_module(m)
with tempfile.TemporaryDirectory() as d:
    first=Path(d)/"first.zip";second=Path(d)/"second.zip"
    m.package(first);m.package(second)
    assert first.read_bytes()==second.read_bytes()
    with zipfile.ZipFile(first) as z:
        expected={p.relative_to(site).as_posix():p.read_bytes() for p in m.website_files()}
        assert set(z.namelist())==set(expected)
        assert all(z.read(name)==data for name,data in expected.items())
    try:m.package(first)
    except FileExistsError:pass
    else:raise AssertionError("existing archive overwritten")
print(f"PASS {len(locations)} canonical pages, {len(codes)} language alternates, exact policy and reproducible website ZIP")
