"""Verify immutable legal text and explicit NoAI reservation."""
from pathlib import Path
import hashlib,re
root=Path(__file__).resolve().parents[1]
p=root/"licenses/drafts/MITCRL-NoAI-STANDALONE-1.0-draft-1.txt"
data=p.read_bytes()
assert hashlib.sha256(data).hexdigest()=="e91789923088740bd095bc1d55400f84987a8633bae29716ac69c7fe37e80785"
assert data==(root/"website/mitcrl-noai-standalone-draft.txt").read_bytes()
assert b"non-operative consultation proposal" in data
assert b"MUST NOT exercise rights" in data and b"expressly reserved" in data
assert b"mandatory law permits" in data and b"Previously valid grants" in data
assert len(re.findall(rb"^\([a-g]\) ",data,re.M))==7
assert b"MIT License" in (root/"LICENSE").read_bytes()
old={"MITCRL-1.0-draft-2":"b7560645dfea5b16a686f871d4257d8e894cd181373f61d743c97d1b91774e70","MITCRL-1.0-draft-3":"aff0df02d335256ac0e8878a0a8e08dbebd6d648a4338e9f859323da60100ae8","MITCRL-1.0-draft-4":"d6d5f027145ea5b35e0f88965f3bb64b10341ab1d7b4ae3ea734da6d3fedd8f0"}
assert len(list((root/"versions").glob("*/LICENSE")))==3
for folder,sha in old.items():assert hashlib.sha256((root/"versions"/folder/"LICENSE").read_bytes()).hexdigest()==sha
print("PASS immutable original, seven AI exclusions, prior grants and separate MIT tooling license")
