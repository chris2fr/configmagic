#!/bin/sh
# Build the website: /en/, /fr/ and /es/ (one MkDocs build each) and a landing page at the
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
# the version the site speaks of: the latest tag, else the newest release notes
version=$(git describe --tags --abbrev=0 --match 'v*' 2>/dev/null || ls .github/release-notes | sed -n 's/^\(v[0-9.]*\)\.md$/\1/p' | sort -V | tail -1)
export SITE_VERSION_LINE="Configmagic $version"
rm -rf site
(cd mkdocs && "$mkdocs" build --strict -q -f mkdocs.en.yml && "$mkdocs" build --strict -q -f mkdocs.fr.yml && "$mkdocs" build --strict -q -f mkdocs.es.yml)
"$python" scripts/make-landing.py
# the one-line Linux install: https://www.configmagic.com/install.sh
cp scripts/install-linux.sh site/install.sh
# what an AI agent reads first
cp mkdocs/llms.txt site/llms.txt
