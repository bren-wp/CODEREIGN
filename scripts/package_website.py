"""Create a reproducible MITCRL static website archive without overwriting."""
from pathlib import Path
import argparse
import zipfile

ROOT = Path(__file__).resolve().parents[1]
SITE = ROOT / "website"

def website_files():
    for path in sorted(SITE.rglob("*")):
        if path.is_symlink():
            raise ValueError(f"symlink not allowed: {path}")
        if path.is_file():
            if any(part.startswith(".") for part in path.relative_to(SITE).parts):
                raise ValueError(f"hidden path not allowed: {path}")
            yield path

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
