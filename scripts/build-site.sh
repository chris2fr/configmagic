#!/bin/sh
# Build the website: /en/ and /fr/ (one MkDocs build each) and a landing page at the
# root that sends people to the language their browser prefers. Output: site/
# Uses the project's virtualenv (.venv, made by `just venv`) when it exists, else mkdocs and python3 from PATH.
set -eu
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
if [ -x "$root/.venv/bin/mkdocs" ]; then
  mkdocs="$root/.venv/bin/mkdocs"
  python="$root/.venv/bin/python"
else
  mkdocs=mkdocs
  python=python3
fi
rm -rf site
(cd mkdocs && "$mkdocs" build --strict -q -f mkdocs.en.yml && "$mkdocs" build --strict -q -f mkdocs.fr.yml)
"$python" scripts/make-landing.py
# the one-line Linux install: https://www.configmagic.com/install.sh
cp scripts/install-linux.sh site/install.sh
