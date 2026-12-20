#!/bin/sh
# Build the website: /en/ and /fr/ (one MkDocs build each) and a landing page at the
# root that sends people to the language their browser prefers. Output: site/
venvbin=dirname "$(dirname "$0")/../.venv/bin/python"`
mkdocsexec="$venvbin/mkdocs"`
set -eu
cd "$(dirname "$0")/.."
rm -rf site
(cd mkdocs && $mkdocsexec build --strict -q -f mkdocs.en.yml && $mkdocsexec build --strict -q -f mkdocs.fr.yml)
$venvbin/python3 scripts/make-landing.py
