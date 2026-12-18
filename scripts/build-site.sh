#!/bin/sh
# Build the website: /en/ and /fr/ (one MkDocs build each) and a landing page at the
# root that sends people to the language their browser prefers. Output: site/
set -eu
cd "$(dirname "$0")/.."
rm -rf site
(cd mkdocs && mkdocs build --strict -q -f mkdocs.en.yml && mkdocs build --strict -q -f mkdocs.fr.yml)
python3 scripts/make-landing.py
