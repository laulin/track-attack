"""Render the player manual with embedded artwork and working links."""

from pathlib import Path
from urllib.parse import urljoin
from xml.etree import ElementTree as ET

from markdown import markdown
from weasyprint import HTML


ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs"
ONLINE = "https://github.com/laulin/track-attack/blob/main/docs/"


def main():
    source = (DOCS / "manual.md").read_text(encoding="utf-8")
    body = markdown(source, extensions=["tables", "toc"])
    manual = ET.fromstring(f"<main>{body}</main>")
    manual.insert(0, ET.Element("img", src="images/track-attack.jpg", alt="Track Attack"))

    # Keep navigation inside the PDF. Other repository files are available online.
    for link in manual.iter("a"):
        href = link.attrib["href"]
        if not href.startswith("#"):
            base = ONLINE.replace("/blob/", "/tree/") if href.endswith("/") else ONLINE
            link.set("href", urljoin(base, href))
    for image in manual.iter("img"):
        image.set("src", (DOCS / image.attrib["src"]).resolve(strict=True).as_uri())

    title = manual.findtext("h1")
    content = ET.tostring(manual, encoding="unicode", method="html")
    document = HTML(string=f'<html lang="en"><title>{title}</title>{content}</html>')
    document.write_pdf(ROOT / "bin/manual.pdf", stylesheets=[Path(__file__).with_suffix(".css")])


if __name__ == "__main__":
    main()
