"""Package universal license review material; no executable or installation required."""
from pathlib import Path
import argparse
import zipfile

ROOT = Path(__file__).resolve().parents[1]
def entries():
    fixed = {"LICENSE-MITCRL-DRAFT.txt":"LICENSE-MITCRL",
             "MITCRL-POLICY.json":"MITCRL-POLICY.json",
             "RIGHTS-NOTICE.md":"RIGHTS-NOTICE.md",
             "README.md":"docs/en/UNIVERSAL-USE.md",
             "LICENSING.md":"LICENSING.md"}
    result = {name:(ROOT/file).read_bytes() for name,file in fixed.items()}
    for path in sorted((ROOT/"docs/licenses").glob("*.md")):
        result["languages/"+path.name]=path.read_bytes()
    result["languages/catalog.json"]=(ROOT/"docs/licenses/catalog.json").read_bytes()
    for path in sorted((ROOT/"schemas").glob("*.json")):
        result["schemas/"+path.name]=path.read_bytes()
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
