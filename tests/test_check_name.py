# SPDX-License-Identifier: Apache-2.0
"""Tests of the name check: the finds, the cookie names, the markers, exemptions and exit codes."""

import contextlib
import io
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

import check_name  # noqa: E402


def make_repository(root: Path, files: dict[str, str]) -> None:
    subprocess.run(["git", "init", "--quiet"], cwd=root, check=True)
    for name, content in files.items():
        path = root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content, encoding="utf-8", newline="")


def run(files: dict[str, str], argv: tuple[str, ...] = ()) -> tuple[int, str]:
    with tempfile.TemporaryDirectory() as directory:
        make_repository(Path(directory), files)
        output = io.StringIO()
        with contextlib.redirect_stdout(output), contextlib.redirect_stderr(output):
            status = check_name.main(argv, Path(directory))
        return status, output.getvalue()


class Finds(unittest.TestCase):
    def test_the_name_in_any_case_and_form(self):
        lines = (
            "wishlist",
            "Wishlist",
            "WishList",
            "WISHLIST_DATABASE_URL",
            "import '@wishlist/theme'",
            "https://github.com/ostendorf-cloud/wishlist",
        )
        for line in lines:
            with self.subTest(line):
                self.assertEqual(len(check_name.find_in_line(line)), 1)

    def test_the_line_and_the_column(self):
        status, output = run({"docs/page.md": "# My Wishes\nrun wishlist\n"})
        self.assertEqual(status, 1)
        self.assertIn('docs/page.md:2:5: "wishlist"', output)

    def test_the_name_in_a_path(self):
        status, output = run({"charts/wishlist/Chart.yaml": "name: my-wishes\n"})
        self.assertEqual(status, 1)
        self.assertIn('charts/wishlist/Chart.yaml:0:8: "wishlist" in the path', output)

    def test_the_path_of_a_binary_file(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            make_repository(root, {"a.txt": "text\n"})
            (root / "wishlist.png").write_bytes(b"\x89PNG\xff")
            problems, read = check_name.scan(root, check_name.listed_files(root))
        self.assertEqual(problems, ['wishlist.png:0:1: "wishlist" in the path'])
        self.assertEqual(read, 1)


class Cookies(unittest.TestCase):
    def test_the_eight_cookie_names_are_allowed(self):
        for prefix in ("", "__Host-"):
            for cookie in ("session", "csrf", "guest", "oidc"):
                name = f"{prefix}wishlist_{cookie}"
                with self.subTest(name):
                    self.assertEqual(check_name.find_in_line(f'the cookie "{name}".'), [])

    def test_other_names_that_look_like_a_cookie_are_found(self):
        for name in ("wishlist_locale", "wishlist_sessions", "my_wishlist_session"):
            with self.subTest(name):
                self.assertEqual(len(check_name.find_in_line(name)), 1)


class Exemptions(unittest.TestCase):
    def test_exempt_paths_are_not_read(self):
        status, _ = run(
            {
                "CHANGELOG.md": "wishlist\n",
                "decisions/0001-wishlist.md": "wishlist\n",
                "apps/docs/public/en-US/getting-started/what-is-wishlist/index.html": "old\n",
                "README.md": "My Wishes\n",
            }
        )
        self.assertEqual(status, 0)

    def test_a_marker_with_a_reason_exempts_its_line(self):
        status, _ = run({"a.py": 'OLD = "wishlist"  # name-ok: the old address\n'})
        self.assertEqual(status, 0)

    def test_a_marker_without_a_reason_is_a_finding(self):
        status, output = run({"a.py": 'OLD = "wishlist"  # name-ok:\n'})
        self.assertEqual(status, 1)
        self.assertIn("a.py:1: name-ok needs a reason", output)
        self.assertIn('a.py:1:8: "wishlist"', output)


class ExitCodes(unittest.TestCase):
    def test_no_file_fails(self):
        status, output = run({})
        self.assertEqual(status, 1)
        self.assertIn("nothing was checked", output)

    def test_an_argument_is_a_usage_error(self):
        status, _ = run({"a.txt": "text\n"}, ("--fix",))
        self.assertEqual(status, 2)


if __name__ == "__main__":
    unittest.main()
