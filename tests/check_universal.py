"""Independently verify platform-neutral distribution and the browser ZIP."""
from pathlib import Path
import importlib.util
import subprocess
import tempfile
import zipfile
import json
import hashlib
import sys
sys.dont_write_bytecode=True
root=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location("package_license",root/"scripts/package_license.py")
m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
with tempfile.TemporaryDirectory() as d:
    first=Path(d)/"first.zip";second=Path(d)/"second.zip";browser=Path(d)/"browser.zip"
    m.package(first);m.package(second)
    assert first.read_bytes()==second.read_bytes()
    with zipfile.ZipFile(first) as z:
        assert z.testzip() is None
        assert set(z.namelist())==set(m.entries())
        assert all(z.read(n)==v for n,v in m.entries().items())
        assert not any(n.lower().endswith((".json",".exe",".app",".apk",".dmg",".so",".dll")) for n in z.namelist())
        assert len([n for n in z.namelist() if n.startswith("translations/") and n.endswith(".txt")])==25
        assert not any(n.endswith(".js") for n in z.namelist())
        for p in (root/"licenses/translations/standalone-1.0-draft-1").glob("*.txt"):
            assert z.read("translations/"+p.name)==p.read_bytes()
        assert "LEGAL-REVIEW-CHECKLIST.md" in z.namelist()
        assert z.read("review-candidate/draft-2-en.txt")==(root/"licenses/drafts/MITCRL-NoAI-STANDALONE-1.0-draft-2.txt").read_bytes()
        assert z.read("review-candidate/draft-2-hr.txt")==(root/"licenses/translations/standalone-1.0-draft-2/hr.txt").read_bytes()
        for doc in ("README.md","LEGAL-REVIEW-CHECKLIST.md"):
            assert b"review-candidate/draft-2-en.txt" in z.read(doc)
    try:m.package(first)
    except FileExistsError:pass
    else:raise AssertionError("overwrote archive")
    assert m.entries()["MITCRL-LICENSE-DRAFT.txt"]==(root/"website/mitcrl-noai-standalone-draft.txt").read_bytes()
    subprocess.run(["node","tests/check_text_generator.js"],cwd=root,check=True)
print("PASS universal text-only license package, deterministic ZIP and one-file generator")
