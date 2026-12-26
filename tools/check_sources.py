"""Reject unexpected tracked files without logging private filenames."""
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
ALLOWED = re.compile(
    r"(?:\.gitignore|README\.md|THIRD_PARTY\.md|VERSION|go\.(?:mod|sum)"
    r"|desktop_windows\.go|panepals\.py|install-linux\.sh|Sources/Info\.plist"
    r"|Sources/[\w-]+\.swift|(?:play|studio)/[\w-]+\.go|tools/[\w-]+\.(?:py|sh))",
    re.ASCII,
)


def check():
    index = subprocess.check_output(["git", "ls-files", "--stage", "-z"], cwd=ROOT)
    if not index:
        sys.exit("No tracked sources found")
    tracked = set()
    for entry in index.rstrip(b"\0").split(b"\0"):
        meta, raw = entry.split(b"\t", 1)
        mode, oid, stage = meta.split()
        name = raw.decode("utf-8", "replace")
        path = ROOT / name
        if (stage != b"0" or mode not in (b"100644", b"100755")
                or not ALLOWED.fullmatch(name) or path.parent.is_symlink()
                or path.is_symlink() or not path.is_file()):
            sys.exit("Unexpected tracked file or index state. Review locally before building.")
        tracked.add(path)
        staged = subprocess.check_output(["git", "cat-file", "blob", oid], cwd=ROOT)
        for data in (staged, path.read_bytes()):
            try:
                data.decode("utf-8")
            except UnicodeDecodeError:
                sys.exit("Non-UTF-8 file detected. Review locally before building.")
            if b"\0" in data:
                sys.exit("Binary file detected. Review locally before building.")

            if path.suffix == ".go":
                for line in data.splitlines():
                    if line.lstrip().startswith(b"//go:embed") and not (
                        name == "desktop_windows.go" and line.strip() == b"//go:embed THIRD_PARTY.md"
                    ):
                        sys.exit("Unexpected Go embed directive. Review before building.")

    # Package builds can include Go files that are still outside the index.
    for package in ("play", "studio"):
        if any(p not in tracked for p in (ROOT / package).glob("*.go")):
            sys.exit("Review and stage new Go sources before building.")


if __name__ == "__main__":
    check()
