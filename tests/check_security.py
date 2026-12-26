"""Regression checks for the active static license distribution, not a penetration test."""
from pathlib import Path
from html.parser import HTMLParser
from urllib.parse import urlsplit
import importlib.util
import re
import sys
import tempfile
import shutil
sys.dont_write_bytecode=True
root=Path(__file__).resolve().parents[1]
site=root/"website"
class Page(HTMLParser):
    def __init__(self):
        super().__init__();self.csp=[];self.forms=0;self.disabled=False
    def handle_starttag(self,tag,attrs):
        attrs=dict(attrs)
        assert not any(k.startswith("on") for k in attrs), (tag,attrs)
        assert tag not in ("iframe","object","embed","base"),tag
        if tag=="meta" and attrs.get("http-equiv","").lower()=="content-security-policy":self.csp.append(attrs["content"])
        if tag in ("script","img") or (tag=="link" and attrs.get("rel") in ("stylesheet","icon")):
            value=attrs.get("src") or attrs.get("href")
            assert value,value
            split=urlsplit(value);assert not split.netloc and not split.scheme,value
        if tag=="form":self.forms+=1
        if tag=="fieldset" and "disabled" in attrs:self.disabled=True
    def handle_endtag(self,tag):pass
for p in site.rglob("*.html"):
    text=p.read_text()
    page=Page();page.feed(text)
    assert len(page.csp)==1,p
    for directive in ("default-src 'none'","form-action 'none'","base-uri 'none'"):
        assert directive in page.csp[0],p
    assert "'unsafe-inline'" not in page.csp[0]
    assert not re.search(r"<script\b[^>]*>\s*[^<\s]",text),p
    if p.name=="index.html" and p.parent==site:
        assert page.forms==1 and page.disabled
        assert "connect-src 'none'" in page.csp[0]
    else:assert page.forms==0
js=(site/"license-generator.js").read_text()
assert ".innerHTML" not in js and "eval(" not in js and "fetch(" not in js and "XMLHttpRequest" not in js
assert "textContent" in js and "Object.hasOwn" in js
# Recognizable high-confidence private key and token signatures, not a complete secrets scanner.
secret=re.compile(r"-----BEGIN (?:OPENSSH |RSA |EC |DSA )?PRIVATE KEY-----|gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{40,}|AKIA[A-Z0-9]{16}")
for p in root.glob("**/*"):
    if p.is_file() and p.suffix in (".go",".json",".exe",".dll",".apk"):
        raise AssertionError(f"Unexpected obsolete program file: {p}")
    if p.is_file() and p.suffix in (".md",".txt",".js",".py",".html",".yml",".tsv",".svg") and p.name!="check_security.py":
        assert not secret.search(p.read_text(encoding="utf-8")),f"Possible credential in {p.relative_to(root)}"
# Verify the packager fails before writing an archive containing injected files.
spec=importlib.util.spec_from_file_location("pack",root/"scripts/package_website.py")
m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
with tempfile.TemporaryDirectory() as d:
    dest=Path(d)/"site"
    shutil.copytree(site,dest);m.SITE=dest
    assert list(m.website_files())
    for name in ("debug.txt",".secret","unexpected.js"):
        x=dest/name;x.write_text("test")
        try:list(m.website_files())
        except ValueError:pass
        else:raise AssertionError(name)
        x.unlink()
    x=dest/"injected";x.symlink_to(root/"LICENSE")
    try:list(m.website_files())
    except ValueError:pass
    else:raise AssertionError("symlink accepted")
    x.unlink()
    (dest/"index.html").unlink()
    try:list(m.website_files())
    except ValueError:pass
    else:raise AssertionError("missing file accepted")
ci=(root/".github/workflows/ci.yml").read_text()
assert "pull_request_target" not in ci and "persist-credentials: false" in ci
assert "contents: read" in ci and ci.count("contents: write")==1
release=ci.split("  prerelease:",1)[1]
assert "actions/checkout" not in release and "python3 scripts/" not in release and "--prerelease" in release
assert all(re.fullmatch(r"[a-f0-9]{40}",s) for s in re.findall(r"uses: [^@\s]+@([^\s]+)",ci))
print("PASS static CSP, no remote resources, fail-closed form, source inventory, archive rejection and release permission checks")
