# SPDX-License-Identifier: Apache-2.0
"""Checks that the old name of the product does not come back.

The product is called My Wishes in texts and `my-wishes` in technical names. This check
finds `wishlist` in any case, in the content of a file and in its path.

The cookies keep the old name: `__Host-wishlist_session`, `..._csrf`, `..._guest` and
`..._oidc`, and their forms without `__Host-`. A new name would sign everybody out, and
guests would lose access to their reservations and pledges.

Output: one line per finding with file, line, column and the found text. A finding in a
path has line 0 and the column in the path. Exit 0 when nothing is found, 1 on a finding
or when no file was read, 2 on a usage error.

Exemptions:
- A path in EXEMPT_PATHS (a directory prefix or a file), each with its reason.
- A single line with the marker `name-ok: <reason>` in a comment. The reason is required.
  A marker without a reason is a finding and exempts nothing.

Skipped without a note: files that are not UTF-8 text. Their paths are checked.
"""

from __future__ import annotations

import re
import subprocess
import sys
from collections.abc import Iterable, Sequence
from pathlib import Path

# Paths that are not checked: a file or a directory prefix. One reason each.
EXEMPT_PATHS: tuple[str, ...] = (
    "CHANGELOG.md",  # history written by the releases, never edited
    "decisions/",  # decision records, history
    "scripts/check_name.py",  # holds the name it looks for
    "tests/test_check_name.py",  # holds the name as test data
    # The redirect pages of the old address of the documentation.
    "apps/docs/public/en-US/getting-started/what-is-wishlist/index.html",
    "apps/docs/public/de-DE/getting-started/what-is-wishlist/index.html",
)

OLD_NAME = re.compile(r"wishlist", re.IGNORECASE)
# The cookies, as whole names: `wishlist_sessions` or `wishlist_locale` are findings.
COOKIE = re.compile(
    r"(?<![A-Za-z0-9_])(?:__Host-)?wishlist_(?:session|csrf|guest|oidc)(?![A-Za-z0-9_])"
)

MARKER = re.compile(r"name-ok:(.*)$")
COMMENT_CLOSINGS = ("-->", "*/", "}}")


def reason_of(line: str) -> str | None:
    """Returns the reason of an exemption marker, None without a marker."""
    marker = MARKER.search(line)
    if marker is None:
        return None
    reason = marker.group(1).strip()
    for closing in COMMENT_CLOSINGS:
        if reason.endswith(closing):
            reason = reason[: -len(closing)].strip()
    return reason


def find_in_line(line: str) -> list[tuple[int, str]]:
    """Returns (column, found) for each use of the old name outside the cookie names."""
    line = COOKIE.sub(lambda match: " " * len(match.group(0)), line)
    return [(match.start() + 1, match.group(0)) for match in OLD_NAME.finditer(line)]


def exempt(path: str) -> bool:
    """True when the path is in EXEMPT_PATHS."""
    return any(path == entry or path.startswith(entry.rstrip("/") + "/") for entry in EXEMPT_PATHS)


def scan_text(path: str, text: str) -> list[str]:
    """Returns one message per finding in the text of one file."""
    problems = []
    for number, line in enumerate(text.splitlines(), start=1):
        reason = reason_of(line)
        if reason is not None:
            if re.search(r"[A-Za-z]{3}", reason):
                continue
            problems.append(f"{path}:{number}: name-ok needs a reason")
        for column, found in find_in_line(line):
            problems.append(f'{path}:{number}:{column}: "{found}"')
    return problems


def scan(root: Path, files: Iterable[str]) -> tuple[list[str], int]:
    """Returns the findings and the number of files that were read."""
    problems: list[str] = []
    read = 0
    for path in files:
        if exempt(path):
            continue
        problems.extend(
            f'{path}:0:{column}: "{found}" in the path' for column, found in find_in_line(path)
        )
        try:
            text = (root / path).read_text(encoding="utf-8")
        except OSError, UnicodeDecodeError:
            continue
        read += 1
        problems.extend(scan_text(path, text))
    return problems, read


def listed_files(root: Path) -> list[str]:
    """Tracked files and new files that are not ignored, as git lists them."""
    result = subprocess.run(
        ["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard"],
        cwd=root,
        check=True,
        capture_output=True,
    )
    names = result.stdout.decode("utf-8").split("\0")
    return sorted({name for name in names if name and (root / name).is_file()})


def main(argv: Sequence[str], root: Path | None = None) -> int:
    if argv:
        print("usage: check_name.py", file=sys.stderr)
        return 2
    base = Path(__file__).resolve().parent.parent if root is None else root
    problems, read = scan(base, listed_files(base))
    if read == 0:
        print("no file was read, nothing was checked", file=sys.stderr)
        return 1
    if problems:
        for problem in problems:
            print(problem, file=sys.stderr)
        print(
            f"{len(problems)} finding(s). The product is called My Wishes, `my-wishes` in"
            " technical names, and a list is a wish list.",
            file=sys.stderr,
        )
        return 1
    print(f"{read} file(s) do not use the old name")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
