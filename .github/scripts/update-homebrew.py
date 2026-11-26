"""Update the release URLs and checksums in the Homebrew tap formula."""

import re
import sys
from pathlib import Path

ARCHIVES = {
    f"pkl-reader-sops_{os}_{arch}.tar.gz"
    for os in ("Darwin", "Linux")
    for arch in ("arm64", "x86_64")
}
RELEASE_URL = "https://github.com/pklhub/pkl-reader-sops/releases/download/"
SHA256 = r"[a-f0-9]{64}"


def update_formula(formula_path, checksums_path, tag):
    if not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+(?:[-+][0-9A-Za-z.+-]+)?", tag):
        raise ValueError(f"Invalid release tag: {tag}")

    checksums = {}
    for line in checksums_path.read_text().splitlines():
        digest, filename = line.split()
        if filename in ARCHIVES:
            if filename in checksums or not re.fullmatch(SHA256, digest):
                raise ValueError(f"Invalid or duplicate SHA-256 for {filename}")
            checksums[filename] = digest
    if ARCHIVES - checksums.keys():
        raise ValueError(f"Missing archive checksums: {sorted(ARCHIVES - checksums.keys())}")

    formula = formula_path.read_text()
    formula, count = re.subn(r'^  version "[^"]+"$', f'  version "{tag[1:]}"', formula, flags=re.M)
    if count != 1:
        raise ValueError("Expected exactly one formula version")

    for filename in sorted(ARCHIVES):
        pattern = (
            rf'(?m)^([ \t]+)url "{re.escape(RELEASE_URL)}[^/"]+/{re.escape(filename)}"'
            rf'\n\1sha256 "{SHA256}"$'
        )
        formula, count = re.subn(
            pattern,
            lambda match: (
                f'{match[1]}url "{RELEASE_URL}{tag}/{filename}"\n'
                f'{match[1]}sha256 "{checksums[filename]}"'
            ),
            formula,
        )
        if count != 1:
            raise ValueError(f"Expected exactly one URL and checksum for {filename}")

    formula_path.write_text(formula)


if __name__ == "__main__":
    update_formula(Path(sys.argv[1]), Path(sys.argv[2]), sys.argv[3])
