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
        assert not any(n.lower().endswith((".exe",".app",".apk",".dmg",".so",".dll")) for n in z.namelist())
        assert len([n for n in z.namelist() if n.startswith("languages/") and n.endswith(".md") and n not in ("languages/README.md",) and not n.endswith("-full-draft.md")])==26
    try:m.package(first)
    except FileExistsError:pass
    else:raise AssertionError("overwrote archive")
    subprocess.run(["node","tests/check_bundle.js",str(browser)],cwd=root,check=True)
    with zipfile.ZipFile(browser) as z:
        assert z.testzip() is None
        assert set(z.namelist())=={"LICENSE-MITCRL-DRAFT.txt","MITCRL-POLICY.json","MITCRL-RIGHTS-NOTICE.txt","README.txt"}
        assert z.read("LICENSE-MITCRL-DRAFT.txt")== (root/"LICENSE-MITCRL").read_bytes()
        policy=z.read("MITCRL-POLICY.json");p=json.loads(policy)
        assert p["project"]=="Projekt čćž" and p["status"]=="draft"
        assert all(p["permissions"][k]=="restricted" for k in ("aiInference","aiTraining","fineTuning","datasets","aiRetrieval","aiEvaluation","aiDistillation"))
        assert hashlib.sha256(policy).hexdigest() in z.read("MITCRL-RIGHTS-NOTICE.txt").decode()
print("PASS universal license package, 26 guides, browser ZIP CRC and exact policy/draft bytes")
