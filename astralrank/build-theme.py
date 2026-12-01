#!/usr/bin/env python3
"""Build web/css/astralrank.css from astralrank/astralrank.css.in.

The logos are inlined as data URIs so the CSS bundle needs no extra
esbuild loader (the upstream Dockerfile only declares .woff and .woff2).

Usage: python3 astralrank/build-theme.py
"""
from pathlib import Path
from urllib.parse import quote

ROOT = Path(__file__).resolve().parent.parent
BRAND = ROOT / "astralrank" / "brand"


def data_uri(svg_file: str) -> str:
    svg = (BRAND / svg_file).read_text().strip()
    return "data:image/svg+xml," + quote(svg, safe=" =:/,.-'()")


def main() -> None:
    css = (ROOT / "astralrank" / "astralrank.css.in").read_text()
    css = css.replace("@LOGO_ENCRE@", data_uri("astralrank-logo-encre.svg"))
    css = css.replace("@LOGO_BLANC@", data_uri("astralrank-logo-blanc.svg"))
    out = ROOT / "web" / "css" / "astralrank.css"
    out.write_text(css)
    print(f"wrote {out.relative_to(ROOT)} ({len(css)} bytes)")


if __name__ == "__main__":
    main()
