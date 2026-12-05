#!/usr/bin/env python3
"""Check internal anchors and duplicate IDs in the static documentation."""

from html.parser import HTMLParser
from pathlib import Path


class LinkParser(HTMLParser):
    def __init__(self) -> None:
        super().__init__()
        self.ids: list[str] = []
        self.hrefs: list[str] = []

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        data = dict(attrs)
        if "id" in data:
            self.ids.append(data["id"] or "")
        if tag == "a" and "href" in data:
            self.hrefs.append(data["href"] or "")


def main() -> None:
    root = Path(__file__).resolve().parent.parent
    pages = [root / "docs/index.html"]
    pages.extend(sorted((root / "docs").glob("*/index.html")))

    for page in pages:
        parser = LinkParser()
        parser.feed(page.read_text(encoding="utf-8"))

        ids = set(parser.ids)
        if len(ids) != len(parser.ids):
            raise SystemExit(f"docs: duplicate id in {page.relative_to(root)}")

        missing = [
            href
            for href in parser.hrefs
            if href.startswith("#") and len(href) > 1 and href[1:] not in ids
        ]
        if missing:
            raise SystemExit(
                f"docs: missing anchors in {page.relative_to(root)}: {', '.join(missing)}"
            )

        print(f"docs ok: {page.relative_to(root)} ({len(ids)} anchors)")


if __name__ == "__main__":
    main()
