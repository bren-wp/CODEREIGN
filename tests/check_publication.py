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

# New review candidate is versioned independently from the published 26-language draft.
for path,digest in {
 "licenses/drafts/MITCRL-NoAI-STANDALONE-1.0-draft-2.txt":"8a1b0bc349f5f4b10f09103ea20cf870bf888937d67f363eb4b0abf2c2c625ea",
 "licenses/translations/standalone-1.0-draft-2/hr.txt":"2a297d9e042e231ae49cb925a9d7cb5031dfc7f5bf0a0d85c64e8420bee7a925"
}.items():
    candidate=(root/path).read_bytes()
    assert hashlib.sha256(candidate).hexdigest()==digest
    assert b"CONSULTATION DRAFT 2" in candidate and b"1.0-draft-2" in candidate
    assert len(re.findall(rb"^[1-8]\. ",candidate,re.M))==8
    assert len(re.findall(rb"^\([a-g]\) ",candidate,re.M))==7
    assert all(candidate.count(key)==1 for key in (b"[year]",b"[rights holder]",b"[project or precisely identified material]"))
    assert candidate not in data and b"1.0-draft-2" not in data
assert b"30 calendar days" in (root/"licenses/drafts/MITCRL-NoAI-STANDALONE-1.0-draft-2.txt").read_bytes()
print("PASS separate draft 2 review texts, exact hashes, eight sections and seven AI exclusions; draft 1 unchanged")
