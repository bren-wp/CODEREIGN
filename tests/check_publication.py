"""Verify release-facing license bytes and independent public identity."""
from pathlib import Path
import hashlib
import json
from html.parser import HTMLParser

root = Path(__file__).resolve().parents[1]
canonical = (root / "versions/MITCRL-1.0-draft-4/LICENSE").read_bytes()
for path in ("LICENSE-MITCRL", "website/mitcrl-license-draft.txt"):
    assert (root / path).read_bytes() == canonical, path
assert b"CONSULTATION DRAFT 4" in canonical
assert b"LicenseRef-MITCRL-1.0-draft-4" in canonical
assert b"https://brendigo.com" in canonical
assert b"MIT License" in (root / "LICENSE").read_bytes()

class Links(HTMLParser):
    def __init__(self):
        super().__init__()
        self.links = []
    def handle_starttag(self, tag, attrs):
        for key, value in attrs:
            if key in ("href", "src") and value:
                self.links.append(value)
site = root / "website"
parser = Links()
parser.feed((site / "index.html").read_text(encoding="utf-8"))
for link in parser.links:
    if not link.startswith(("#", "https:", "mailto:")):
        assert (site / link.split("#",1)[0]).is_file(), link
assert "https://brendigo.com" in parser.links
assert "mailto:info@brendigo.com" in parser.links
assert "mitcrl-license-draft.txt" in parser.links
print("PASS canonical publication, operative license preservation, publisher and local website links")
print("Draft SHA-256:", hashlib.sha256(canonical).hexdigest())

policy_bytes = (root / "MITCRL-POLICY.json").read_bytes()
declaration = json.loads(policy_bytes)
ai = ("aiInference","aiTraining","fineTuning","datasets","aiRetrieval","aiEvaluation","aiDistillation")
assert all(declaration["permissions"][k] == "restricted" for k in ai)
notice = (root / "RIGHTS-NOTICE.md").read_text(encoding="utf-8")
assert hashlib.sha256(policy_bytes).hexdigest() in notice
assert hashlib.sha256(canonical).hexdigest() in notice
print("PASS repository draft all-AI restrictions and exact rights notice hashes")
