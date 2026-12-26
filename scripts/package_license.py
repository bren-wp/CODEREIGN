"""Package the review text and translations; never overwrite existing files."""
from pathlib import Path
import argparse
import zipfile
ROOT=Path(__file__).resolve().parents[1]
def read(path):
    if any(x.is_symlink() for x in (path,*path.parents) if x.is_relative_to(ROOT)) or not path.is_file() or not path.resolve().is_relative_to(ROOT):
        raise ValueError(f"Unexpected source: {path}")
    if path.stat().st_size>128*1024:
        raise ValueError(f"Oversized source: {path}")
    return path.read_bytes()
def entries():
    fixed={"MITCRL-LICENSE-DRAFT.txt":"licenses/drafts/MITCRL-NoAI-STANDALONE-1.0-draft-1.txt",
           "README.md":"docs/en/STANDALONE-NOAI.md",
           "LEGAL-REVIEW-CHECKLIST.md":"docs/en/LEGAL-REVIEW-CHECKLIST.md",
           "TRANSLATION-STATUS.md":"docs/licenses/STANDALONE-TRANSLATIONS.md",
           "review-candidate/draft-2-en.txt":"licenses/drafts/MITCRL-NoAI-STANDALONE-1.0-draft-2.txt",
           "review-candidate/draft-2-hr.txt":"licenses/translations/standalone-1.0-draft-2/hr.txt"}
    result={name:read(ROOT/file) for name,file in fixed.items()}
    for name in ("README.md","LEGAL-REVIEW-CHECKLIST.md"):
        result[name]=result[name].decode("utf-8").replace("../../licenses/drafts/MITCRL-NoAI-STANDALONE-1.0-draft-1.txt","MITCRL-LICENSE-DRAFT.txt").replace("../licenses/STANDALONE-TRANSLATIONS.md","TRANSLATION-STATUS.md").replace("../../licenses/drafts/MITCRL-NoAI-STANDALONE-1.0-draft-2.txt","review-candidate/draft-2-en.txt").replace("../../licenses/translations/standalone-1.0-draft-2/hr.txt","review-candidate/draft-2-hr.txt").encode()
    catalog=(ROOT/"docs/licenses/languages.tsv").read_text(encoding="utf-8").splitlines()
    codes=[line.split("\t")[0] for line in catalog if not line.startswith("en\t")]
    import re
    if len(codes)!=25 or len(set(codes))!=25 or not all(re.fullmatch(r"[a-z]{2}(?:-[A-Za-z]{4})?",c) for c in codes):
        raise ValueError("Invalid language catalog")
    for code in codes:result["translations/"+code+".txt"]=read(ROOT/"licenses/translations/standalone-1.0-draft-1"/(code+".txt"))
    return result
def package(destination):
    data=entries()
    with zipfile.ZipFile(destination,"x",compression=zipfile.ZIP_DEFLATED) as z:
        for name,value in sorted(data.items()):
            info=zipfile.ZipInfo(name,date_time=(1980,1,1,0,0,0))
            info.compress_type=zipfile.ZIP_DEFLATED
            info.external_attr=0o100644<<16
            z.writestr(info,value)
if __name__=="__main__":
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("destination",type=Path)
    package(parser.parse_args().destination)
