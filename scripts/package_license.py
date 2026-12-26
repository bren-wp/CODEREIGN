"""Package universal license review material; no executable or installation required."""
from pathlib import Path
import argparse
import zipfile

ROOT = Path(__file__).resolve().parents[1]
def entries():
    fixed = {"MITCRL-LICENSE-DRAFT.txt":"licenses/drafts/MITCRL-NoAI-STANDALONE-1.0-draft-1.txt",
             "README.md":"docs/en/STANDALONE-NOAI.md",
             "archive/earlier-configurable-draft.txt":"LICENSE-MITCRL"}
    result = {name:(ROOT/file).read_bytes() for name,file in fixed.items()}
    result["README.md"]=result["README.md"].decode("utf-8").replace("../../licenses/drafts/MITCRL-NoAI-STANDALONE-1.0-draft-1.txt","MITCRL-LICENSE-DRAFT.txt").replace("../licenses/STANDALONE-TRANSLATIONS.md","TRANSLATION-STATUS.md").encode("utf-8")
    result["LEGAL-REVIEW-CHECKLIST.md"]=(ROOT/"docs/en/LEGAL-REVIEW-CHECKLIST.md").read_bytes()
    for path in sorted((ROOT/"docs/licenses").glob("*.md")):
        if path.name!="STANDALONE-TRANSLATIONS.md":
            result["archive/languages/"+path.name]=path.read_bytes()
    for path in sorted((ROOT/"licenses/translations/standalone-1.0-draft-1").glob("*.txt")):
        result["translations/"+path.name]=path.read_bytes()
    result["TRANSLATION-STATUS.md"]=(ROOT/"docs/licenses/STANDALONE-TRANSLATIONS.md").read_bytes()
    return result

def package(destination):
    with zipfile.ZipFile(destination,"x",compression=zipfile.ZIP_DEFLATED) as z:
        for name,data in sorted(entries().items()):
            info=zipfile.ZipInfo(name,date_time=(1980,1,1,0,0,0))
            info.compress_type=zipfile.ZIP_DEFLATED
            info.external_attr=0o100644<<16
            z.writestr(info,data)

if __name__=="__main__":
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("destination",type=Path)
    package(parser.parse_args().destination)
