VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build test dist
build:
	CGO_ENABLED=0 go build -ldflags '$(LDFLAGS)' -o configmagic .
	CGO_ENABLED=0 go build -ldflags '$(LDFLAGS)' -o configmagic-server ./cmd/configmagic-server
	CGO_ENABLED=0 go build -ldflags '$(LDFLAGS)' -o configmagic-hub ./cmd/configmagic-hub
test:
	@if command -v python3 >/dev/null; then PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -q -s services; fi
	go test -p 1 ./...
dist:
	sh scripts/dist.sh '$(LDFLAGS)'

.PHONY: dist-bundled
dist-bundled:
	BUNDLE=1 sh scripts/dist.sh '$(LDFLAGS)'

.PHONY: desktop
desktop:
	cd desktop && wails build -skipbindings
