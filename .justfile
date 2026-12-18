# ConfigMagic: common tasks. Run `just` to list them.
# The Makefile does the same for build, test, dist and desktop (CI uses it); this adds the website.

set shell := ["bash", "-euo", "pipefail", "-c"]

version := `git describe --tags --always --dirty 2>/dev/null || echo dev`
ldflags := "-s -w -X main.version=" + version

# List the recipes.
default:
    @just --list

# Build the command-line program and the server program (static, no CGO) into ./configmagic and ./configmagic-server.
build:
    CGO_ENABLED=0 go build -ldflags '{{ldflags}}' -o configmagic .
    CGO_ENABLED=0 go build -ldflags '{{ldflags}}' -o configmagic-server ./cmd/configmagic-server

# Run the tests (needs fossil on the PATH, otherwise the Fossil tests are skipped).
test:
    go test -p 1 ./...

# Check formatting and run go vet on the main module.
lint:
    test -z "$(gofmt -l .)" || { gofmt -l .; echo "gofmt: run 'gofmt -w .'"; exit 1; }
    go vet ./...

# Everything to run before pushing.
check: lint test

# Cross-compile the command line for Linux, macOS and Windows into dist/.
dist:
    sh scripts/dist.sh '{{ldflags}}'

wails_version := "v2.17.2"
# Same, with Fossil embedded: needs fossil-bin/fossil-<os>-<arch>[.exe] (and optionally fossil-bin/SHA256SUMS).
dist-bundled:
    BUNDLE=1 sh scripts/dist.sh '{{ldflags}}'

# On Linux the desktop app links against WebKitGTK 4.1 (Fedora, Arch, Ubuntu 24.04+). Ubuntu 22.04
# only has 4.0: run `just webkit_tags= desktop` there.
webkit_tags := if os() == "linux" { "webkit2_41" } else { "" }

# Install Wails v2 (the version this project uses) so another wails on the PATH cannot get in the way.
wails:
    go install github.com/wailsapp/wails/v2/cmd/wails@{{wails_version}}

# Build the desktop app for this machine into desktop/build/bin (see docs/cli.md for prerequisites).
desktop: wails
    cd desktop && "$(go env GOPATH)/bin/wails" build -tags '{{webkit_tags}}' -skipbindings

# Vet the desktop module (on Linux this needs libgtk-3-dev and libwebkit2gtk-4.1-dev).
vet-desktop:
    cd desktop && go vet -tags '{{webkit_tags}}' ./...

# Open the browser GUI.
gui: build
    ./configmagic gui

# Create the Python virtualenv (.venv) with what the website build needs. Safe to run again.
venv:
    test -x .venv/bin/python || python3 -m venv .venv
    .venv/bin/pip install --quiet --upgrade mkdocs babel pymdown-extensions

# Build the website into ./site: /en/ (docs/), /fr/ (docs-fr/), a landing page and redirects; then copy it to the web root.
mkdocs: venv
    PATH="$PWD/.venv/bin:$PATH" scripts/build-site.sh
    rsync -a ./site/ /var/www/configmagic

# Same as `mkdocs`.
docs: mkdocs

# Build the website into ./site only (no copy to the web root).
site: venv
    PATH="$PWD/.venv/bin:$PATH" scripts/build-site.sh

# Preview one language while you edit: `just docs-serve` (English, port 8000) or `just docs-serve fr` (French, port 8001).
docs-serve lang="en": venv
    cd mkdocs && ../.venv/bin/mkdocs serve -f mkdocs.{{lang}}.yml -a 127.0.0.1:{{ if lang == "fr" { "8001" } else { "8000" } }}
