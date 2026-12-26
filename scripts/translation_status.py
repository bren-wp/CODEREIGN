"""Generate an evidence ledger for all 26 languages; never invent review approval."""
from pathlib import Path
import hashlib,json
ROOT=Path(__file__).resolve().parents[1]
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def ledger():
    catalog=json.loads((ROOT/"docs/licenses/catalog.json").read_text(encoding="utf-8"))
    source=ROOT/"LICENSE-MITCRL"
    rows=[]
    for item in catalog:
        code=item["code"]
        path=source if code=="en" else ROOT/"docs/licenses"/(code+"-full-draft.md")
        rows.append({"code":code,"language":item["name"],"guide":f"{code}.md","coverage":"canonical-original" if code=="en" else "full-informational-draft" if path.is_file() else "guide-only","fullText":("../../LICENSE-MITCRL" if code=="en" else path.name) if path.is_file() else None,"fullTextSha256":sha(path) if path.is_file() else None,"nativeReview":"pending","legalReview":"pending"})
    return {"licenseId":"LicenseRef-MITCRL-1.0-draft-4","sourceSha256":sha(source),"languages":rows,"allLegalReviewsComplete":False}
if __name__=="__main__":
    (ROOT/"docs/licenses/translation-status.json").write_text(json.dumps(ledger(),ensure_ascii=False,indent=2)+"\n",encoding="utf-8",newline="\n")
