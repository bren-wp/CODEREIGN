"""Create a reproducible MITCRL static website archive without overwriting."""
from pathlib import Path
import argparse
import zipfile

ROOT = Path(__file__).resolve().parents[1]
SITE = ROOT / "website"

def website_files():
    allowed={"CNAME","index.html","style.css","favicon.svg","robots.txt","sitemap.xml","license-generator.js","mitcrl-noai-standalone-draft.txt","languages/index.html","license.html","adoption.html","faq.html","privacy.html","terms.html","contact.html","standalone-data.js",*(f"standalone-data-{i}.js" for i in range(1,6))}
    allowed.update("standalone/"+line.split("\t")[0]+".txt" for line in (ROOT/"docs/licenses/languages.tsv").read_text(encoding="utf-8").splitlines() if not line.startswith("en\t"))
    found=set()
    for path in sorted(SITE.rglob("*")):
        if path.is_symlink():
            raise ValueError(f"symlink not allowed: {path}")
        if path.is_file():
            if any(part.startswith(".") for part in path.relative_to(SITE).parts):
                raise ValueError(f"hidden path not allowed: {path}")
            relative=path.relative_to(SITE).as_posix()
            if relative not in allowed or path.stat().st_size>128*1024:
                raise ValueError(f"Unexpected public file: {relative}")
            found.add(relative)
            yield path
    if found!=allowed:raise ValueError(f"Missing files: {allowed-found}")

def package(destination: Path):
    destination = destination.resolve()
    if destination.is_relative_to(SITE):
        raise ValueError("archive destination must be outside website source")
    files = list(website_files())
    if not files:
        raise ValueError("empty website")
    # Exclusive creation, fixed entry order/timestamps, and exact file bytes.
    with zipfile.ZipFile(destination, "x", compression=zipfile.ZIP_DEFLATED) as z:
        for path in files:
            info = zipfile.ZipInfo(path.relative_to(SITE).as_posix(), date_time=(1980,1,1,0,0,0))
            info.compress_type = zipfile.ZIP_DEFLATED
            info.external_attr = 0o100644 << 16
            z.writestr(info, path.read_bytes())

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("destination", type=Path)
    args = parser.parse_args()
    package(args.destination)
    print(f"Packaged website: {args.destination}")
