# ConfigMagic: common tasks. Run `just` to list them.
# The Makefile does the same for build, test, dist and desktop (CI uses it); this adds the website.

set shell := ["bash", "-euo", "pipefail", "-c"]

version := `git describe --tags --always --dirty 2>/dev/null || echo dev`
ldflags := "-s -w -X main.version=" + version

# List the recipes.
default:
    @just --list

# Build the command-line program (static, no CGO) into ./configmagic.
build:
    CGO_ENABLED=0 go build -ldflags '{{ldflags}}' -o configmagic .

# Run the tests (needs fossil on the PATH, otherwise the Fossil tests are skipped).
test:
    go test ./...

# Check formatting and run go vet on the main module.
lint:
    test -z "$(gofmt -l .)" || { gofmt -l .; echo "gofmt: run 'gofmt -w .'"; exit 1; }
    go vet ./...

# Everything to run before pushing.
check: lint test

# Cross-compile the command line for Linux, macOS and Windows into dist/.
dist:
    sh scripts/dist.sh '{{ldflags}}'

# Build the desktop app for this machine (needs Wails and its prerequisites; see docs/cli.md).
desktop:
    cd desktop && wails build -skipbindings

# Vet the desktop module (on Linux this needs libgtk-3-dev and libwebkit2gtk-4.1-dev).
vet-desktop:
    cd desktop && go vet -tags webkit2_41 ./...

# Open the browser GUI.
gui: build
    ./configmagic gui

# Install what the website build needs.
docs-deps:
    pip install mkdocs pymdown-extensions

# Build the website into ./site (the same build the server runs).
docs:
    cd mkdocs && mkdocs build

# Preview the website at http://127.0.0.1:8000 while you edit docs/.
docs-serve:
    cd mkdocs && mkdocs serve
