# Configmagic: common tasks. Run `just` to list them.
# The Makefile does the same for build, test, dist and desktop (CI uses it); this adds the website.

set shell := ["bash", "-euo", "pipefail", "-c"]

version := `git describe --tags --always --dirty 2>/dev/null || echo dev`
ldflags := "-s -w -X main.version=" + version

# List the recipes.
default:
    @just --list

# The Fossil every build carries and every test should use.
fossil_version := "2.28"

# Build the command-line program and the server program (static, no CGO), Fossil inside, into ./configmagic and ./configmagic-server.
build:
    sh scripts/with-fossil.sh {{fossil_version}} sh -c 'CGO_ENABLED=0 go build -tags "$BUNDLE_TAG" -ldflags "{{ldflags}}" -o configmagic . && CGO_ENABLED=0 go build -tags "$BUNDLE_TAG" -ldflags "{{ldflags}}" -o configmagic-server ./cmd/configmagic-server'

# Run the tests (needs fossil on the PATH, otherwise the Fossil tests are skipped).
test:
    go test -p 1 ./...

# Check formatting and run go vet on the main module.
lint:
    test -z "$(gofmt -l .)" || { gofmt -l .; echo "gofmt: run 'gofmt -w .'"; exit 1; }
    go vet ./...

# Everything to run before pushing.
check: lint test

# Format the Go code (both modules).
fmt:
    gofmt -w .
    cd desktop && gofmt -w .

# Tidy go.mod and go.sum of both modules.
tidy:
    go mod tidy
    cd desktop && go mod tidy

# The version a build would carry (from git).
version:
    @echo {{version}}

# Remove what the builds produce: the programs, dist/, the website in site/, the desktop app in desktop/build/bin and Python caches. Keeps .venv and fossil-bin.
clean:
    rm -f configmagic configmagic-server configmagic.exe configmagic-server.exe
    rm -rf dist site desktop/build/bin
    find . -name __pycache__ -type d -not -path './.venv/*' -prune -exec rm -rf {} +

# Clean, and also remove the website virtualenv (.venv), the downloaded Fossil programs (fossil-bin/) and the ones embedded for a bundled build.
clean-all: clean
    rm -rf .venv fossil-bin
    rm -f internal/fossilbin/blobs/fossil-*

# Everything: format check, vet, tests, the desktop module and a strict build of the website.
check-all: check vet-desktop site

# Before tagging a release: on master, nothing uncommitted, up to date with origin, notes written, tag not used yet. Usage: `just release-check v0.1.16`.
release-check tag:
    test "$(git rev-parse --abbrev-ref HEAD)" = master || { echo "not on master"; exit 1; }
    test -z "$(git status --porcelain)" || { echo "uncommitted changes"; exit 1; }
    git fetch -q origin master
    test "$(git rev-parse HEAD)" = "$(git rev-parse origin/master)" || { echo "master differs from origin/master"; exit 1; }
    test -f .github/release-notes/{{tag}}.md || { echo "missing .github/release-notes/{{tag}}.md"; exit 1; }
    ! git rev-parse -q --verify refs/tags/{{tag}} >/dev/null || { echo "{{tag}} already exists"; exit 1; }
    @echo "ready to tag {{tag}} at $(git rev-parse --short HEAD)"

# Tag a release and push the tag (the release workflow then builds and publishes it). Runs release-check first. Usage: `just release v0.1.16`.
release tag: (release-check tag) check
    git tag {{tag}}
    git push origin {{tag}}
    @echo "pushed {{tag}}: follow the release workflow on GitHub"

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

# Build the desktop app for this machine, Fossil inside, into desktop/build/bin (see docs/cli.md for prerequisites).
desktop: wails
    sh scripts/with-fossil.sh {{fossil_version}} sh -c 'tags="{{webkit_tags}}${BUNDLE_TAG:+,$BUNDLE_TAG}"; cd desktop && "$(go env GOPATH)/bin/wails" build -tags "${tags#,}" -skipbindings'

# Install on Linux what `just desktop` built, and the command line program. `just install --all-users` for everyone.
install *args: build
    test "$(uname)" = Linux || { echo "just install is for Linux; elsewhere use the release's installer"; exit 1; }
    sh desktop/packaging/linux/install.sh {{args}}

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
